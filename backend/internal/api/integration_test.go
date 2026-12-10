package api

// Pruebas de integración de los flujos críticos contra PostgreSQL real.
// Se ejecutan solo si TEST_DATABASE_URL apunta a una base desechable:
//
//	$env:TEST_DATABASE_URL="postgres://sigo:sigo_taller_2026@localhost:5436/sigo_test?sslmode=disable"; go test -v ./...

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"sigo-taller/internal/db"
	"sigo-taller/internal/security"
)

type testClient struct {
	t   *testing.T
	h   http.Handler
	tok string
}

func (c testClient) do(method, path string, body any) (int, map[string]any, []any) {
	c.t.Helper()
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, "/api"+path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if c.tok != "" {
		req.Header.Set("Authorization", "Bearer "+c.tok)
	}
	rr := httptest.NewRecorder()
	c.h.ServeHTTP(rr, req)
	var obj map[string]any
	var arr []any
	raw := rr.Body.Bytes()
	if len(raw) > 0 && raw[0] == '[' {
		_ = json.Unmarshal(raw, &arr)
	} else {
		_ = json.Unmarshal(raw, &obj)
	}
	return rr.Code, obj, arr
}

func setupIntegration(t *testing.T) (http.Handler, func(email string) testClient) {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL no definido: se omiten las pruebas de integración")
	}
	ctx := context.Background()
	pool, err := db.Connect(ctx, url, "America/Guayaquil")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(ctx, `DROP SCHEMA public CASCADE; CREATE SCHEMA public;`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Migrate(ctx, pool, SeedUsers("Taller2026!")); err != nil {
		t.Fatal(err)
	}
	if err := db.Upgrade(ctx, pool); err != nil {
		t.Fatal(err)
	}
	fc, _ := security.NewFileCipher("test-encryption-key")
	loc, err := time.LoadLocation("America/Guayaquil")
	if err != nil {
		loc = time.FixedZone("UTC-5", -5*3600)
	}
	s := New(pool, Config{
		JWTSecret: []byte("integration-secret"),
		TokenTTL:  time.Hour,
		UploadDir: t.TempDir(),
		Location:  loc,
	}, fc)
	if err := s.LoadSettings(ctx); err != nil {
		t.Fatal(err)
	}
	h := s.Handler()
	login := func(email string) testClient {
		code, r, _ := testClient{t: t, h: h}.do("POST", "/auth/login", map[string]any{
			"email": email, "password": "Taller2026!",
		})
		if code != 200 {
			t.Fatalf("login %s: HTTP %d %v", email, code, r)
		}
		return testClient{t: t, h: h, tok: r["token"].(string)}
	}
	return h, login
}

func expectCode(t *testing.T, name string, got, want int, body any) {
	t.Helper()
	if got != want {
		t.Errorf("%s: HTTP %d, se esperaba %d (%v)", name, got, want, body)
	}
}

func TestIntegrationCriticalFlows(t *testing.T) {
	h, login := setupIntegration(t)
	anon := testClient{t: t, h: h}
	adm := login("admin@sigotaller.com")
	rec := login("recepcion@sigotaller.com")
	mec := login("mecanico.torres@sigotaller.com")
	bod := login("bodega@sigotaller.com")
	aud := login("auditor@sigotaller.com")

	t.Run("autenticación y RBAC", func(t *testing.T) {
		c, r, _ := anon.do("POST", "/auth/login", map[string]any{"email": "admin@sigotaller.com", "password": "mal"})
		expectCode(t, "login inválido", c, 401, r)
		c, _, _ = anon.do("GET", "/vehicles", nil)
		expectCode(t, "sin token", c, 401, nil)
		c, _, _ = bod.do("GET", "/invoices", nil)
		expectCode(t, "bodeguero -> facturas", c, 403, nil)
		c, _, _ = mec.do("GET", "/users", nil)
		expectCode(t, "mecánico -> usuarios", c, 403, nil)
		c, r, _ = mec.do("GET", "/auth/me", nil)
		expectCode(t, "me", c, 200, r)
	})

	t.Run("clientes, vehículos y alertas", func(t *testing.T) {
		c, r, _ := rec.do("POST", "/customers", map[string]any{
			"full_name": "Lucía Paredes", "document_number": "1799887766", "phone": "+593991112233", "email": "lucia@ejemplo.com",
		})
		expectCode(t, "crear cliente", c, 201, r)
		custID := int(r["id"].(float64))

		c, r, _ = rec.do("POST", "/customers", map[string]any{
			"full_name": "Duplicado", "document_number": "1799887766",
		})
		expectCode(t, "documento duplicado", c, 409, r)

		c, r, _ = rec.do("POST", "/vehicles", map[string]any{
			"customer_id": custID, "plate": "pcz-7710", "brand": "Kia", "model": "Sportage", "year": 2023,
			"brake_alert": true, "critical_notes": "Revisar pastillas posteriores",
		})
		expectCode(t, "crear vehículo", c, 201, r)
		if alerts, _ := r["alerts"].([]any); len(alerts) != 2 {
			t.Errorf("alertas esperadas 2, obtenidas %v", r["alerts"])
		}
	})

	t.Run("órdenes, choque de bahía RN-03, notas firmadas RN-01 y presupuesto + kardex", func(t *testing.T) {
		start := time.Now().Add(4 * time.Hour).UTC().Format(time.RFC3339)
		end := time.Now().Add(6 * time.Hour).UTC().Format(time.RFC3339)

		c, r, _ := rec.do("POST", "/orders", map[string]any{
			"vehicle_id": 1, "mechanic_id": 3, "bay_id": 1,
			"scheduled_start": start, "scheduled_end": end,
			"entry_reason": "Ruido en suspensión delantera",
		})
		expectCode(t, "crear orden", c, 201, r)
		orderID := int(r["id"].(float64))

		// RN-03: misma bahía en horario solapado debe rechazar 409
		c, r, _ = rec.do("POST", "/orders", map[string]any{
			"vehicle_id": 2, "mechanic_id": 4, "bay_id": 1,
			"scheduled_start": start, "scheduled_end": end,
			"entry_reason": "Escaneo OBD-II",
		})
		expectCode(t, "choque de bahía RN-03", c, 409, r)

		// Transición inválida debe devolver 409
		c, r, _ = mec.do("POST", fmt.Sprintf("/orders/%d/status", orderID), map[string]any{"status": "entregado"})
		expectCode(t, "transición inválida", c, 409, r)

		// Flujo válido: ingresado -> en_diagnostico
		c, r, _ = mec.do("POST", fmt.Sprintf("/orders/%d/status", orderID), map[string]any{"status": "en_diagnostico", "note": "En bahía 1"})
		expectCode(t, "pasar a en_diagnostico", c, 200, r)

		// Nota técnica firmada -> inmutable (RN-01)
		c, r, _ = mec.do("POST", fmt.Sprintf("/orders/%d/notes", orderID), map[string]any{
			"findings": "Buje de mesa inferior roto", "work_performed": "Pendiente aprobación",
		})
		expectCode(t, "crear nota técnica", c, 201, r)
		noteID := int(r["id"].(float64))
		c, r, _ = mec.do("POST", fmt.Sprintf("/notes/%d/sign", noteID), map[string]any{"password": "Taller2026!"})
		expectCode(t, "firmar nota técnica", c, 200, r)
		c, r, _ = mec.do("PUT", fmt.Sprintf("/notes/%d", noteID), map[string]any{"findings": "Alterado"})
		expectCode(t, "nota firmada inmutable RN-01", c, 409, r)

		// Presupuesto -> envío -> aprobación OTP -> completar ítem (descuenta stock Kardex)
		c, r, _ = mec.do("POST", fmt.Sprintf("/orders/%d/quotes", orderID), map[string]any{
			"title": "Presupuesto Suspensión y Mantenimiento",
			"items": []map[string]any{{"service_id": 1, "qty": 1}},
		})
		expectCode(t, "crear presupuesto", c, 201, r)
		quoteID := int(r["id"].(float64))
		itemID := int(r["items"].([]any)[0].(map[string]any)["id"].(float64))

		c, r, _ = mec.do("POST", fmt.Sprintf("/quotes/%d/send", quoteID), nil)
		expectCode(t, "enviar presupuesto", c, 200, r)

		c, r, _ = rec.do("POST", fmt.Sprintf("/quotes/%d/otp", quoteID), nil)
		expectCode(t, "generar OTP aprobación", c, 200, r)
		otp := r["demo_otp"].(string)

		c, r, _ = rec.do("POST", fmt.Sprintf("/quotes/%d/approve", quoteID), map[string]any{
			"method": "otp", "otp_code": otp, "signed_by_name": "Mateo Villacís",
		})
		expectCode(t, "aprobar con OTP", c, 200, r)

		c, r, _ = mec.do("POST", fmt.Sprintf("/quote-items/%d/complete", itemID), nil)
		expectCode(t, "completar ítem y descontar kit de repuestos", c, 200, r)
		if consumed, _ := r["consumed_parts"].([]any); len(consumed) != 2 {
			t.Errorf("debían descontarse 2 repuestos del kit, se descontaron %v", r["consumed_parts"])
		}
	})

	t.Run("caja ciega RN-02, facturación y auditoría", func(t *testing.T) {
		c, r, _ := rec.do("POST", "/cash/open", map[string]any{"branch_id": 1, "opening_amount": 100})
		expectCode(t, "abrir caja", c, 201, r)

		c, r, _ = rec.do("GET", "/cash/current", nil)
		expectCode(t, "caja actual", c, 200, r)
		if _, leaked := r["expected_amount"]; leaked {
			t.Error("RN-02: GET /cash/current nunca debe revelar expected_amount")
		}

		c, r, _ = rec.do("POST", "/invoices", map[string]any{
			"customer_id": 1, "branch_id": 1,
			"items":    []map[string]any{{"description": "Servicio frenos", "qty": 1, "unit_price": 100}},
			"payments": []map[string]any{{"method": "efectivo", "amount": 115}},
		})
		expectCode(t, "emitir factura y pago en efectivo", c, 201, r)

		c, r, _ = rec.do("POST", "/cash/close", map[string]any{"counted_amount": 215})
		expectCode(t, "cierre de caja ciego", c, 200, r)
		if r["expected_amount"] != 215.0 || r["difference"] != 0.0 {
			t.Errorf("cierre de caja inesperado: %v", r)
		}

		c, _, arr := aud.do("GET", "/audit?limit=10", nil)
		expectCode(t, "auditor lee audit_log", c, 200, nil)
		if len(arr) == 0 {
			t.Error("audit_log debería tener registros")
		}
		c, _, _ = adm.do("GET", "/admin/telemetry", nil)
		expectCode(t, "admin lee telemetría", c, 200, nil)
	})
}

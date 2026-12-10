package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"sigo-taller/internal/security"
)

func TestPgErrorMapping(t *testing.T) {
	cases := map[string]int{"23P01": 409, "23505": 409, "23503": 400, "23514": 400, "P0001": 409}
	for code, want := range cases {
		he := pgToHTTP(&pgconn.PgError{Code: code, Message: "IMMUTABLE: prueba"})
		if he.Code != want {
			t.Errorf("%s -> %d, se esperaba %d", code, he.Code, want)
		}
	}
	if he := pgToHTTP(&pgconn.PgError{Code: "23P01"}); he.Reason != "bay_overlap" {
		t.Error("la exclusión de bahía debe identificarse como bay_overlap (RN-03)")
	}
	if he := pgToHTTP(&pgconn.PgError{Code: "23505", ConstraintName: "vehicles_plate_key"}); he.Code != 409 {
		t.Error("placa duplicada debe ser 409")
	}
}

func TestHelpers(t *testing.T) {
	if guessEntity("/api/orders/{id}/notes") != "notes" || guessEntity("/api/invoices/{id}") != "invoices" {
		t.Error("guessEntity")
	}
	if !isFinancial("/api/invoices/3") || !isFinancial("/api/cash/close") || isFinancial("/api/vehicles") {
		t.Error("isFinancial")
	}
	if actionFor("GET") != "READ" || actionFor("DELETE") != "DELETE" || actionFor("PATCH") != "UPDATE" {
		t.Error("actionFor")
	}
}

func TestLoginLimiter(t *testing.T) {
	l := newLoginLimiter()
	for i := 0; i < maxLoginFailures; i++ {
		if l.blocked("x") {
			t.Fatal("bloqueado antes de tiempo")
		}
		l.fail("x")
	}
	if !l.blocked("x") {
		t.Error("debe bloquear tras 5 intentos")
	}
	l.reset("x")
	if l.blocked("x") {
		t.Error("reset debe desbloquear")
	}
}

func TestRBACAndMFAMiddleware(t *testing.T) {
	secret := []byte("test-secret")
	s := &Server{
		cfg:       Config{JWTSecret: secret},
		settings:  &settingsCache{vals: map[string]string{"mfa_obligatorio": "false"}},
		mux:       http.NewServeMux(),
		telemetry: newTelemetry(),
	}
	called := false
	s.handle("GET /api/secure-orders", func(c *Ctx) error {
		called = true
		return c.OK(map[string]any{"ok": true})
	}, roles(RoleAdmin, RoleMecanico), technical())

	do := func(token string) int {
		req := httptest.NewRequest("GET", "/api/secure-orders", nil)
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rr := httptest.NewRecorder()
		s.Handler().ServeHTTP(rr, req)
		return rr.Code
	}

	if do("") != 401 {
		t.Error("sin token debe ser 401")
	}
	bodTok, _ := security.IssueToken(secret, security.Claims{UserID: 5, Role: RoleBodeguero}, time.Minute)
	if do(bodTok) != 403 {
		t.Error("rol no autorizado debe ser 403")
	}
	pending, _ := security.IssueToken(secret, security.Claims{UserID: 2, Role: "mfa_pending"}, time.Minute)
	if do(pending) != 401 {
		t.Error("token MFA pendiente no da acceso")
	}
	mecTok, _ := security.IssueToken(secret, security.Claims{UserID: 3, Role: RoleMecanico, MFA: false}, time.Minute)
	if do(mecTok) != 200 || !called {
		t.Error("mecánico debe acceder cuando MFA obligatorio está desactivado")
	}

	s.settings.vals["mfa_obligatorio"] = "true"
	if do(mecTok) != 403 {
		t.Error("sin MFA verificado debe rechazar cuando mfa_obligatorio=true")
	}
	mfaTok, _ := security.IssueToken(secret, security.Claims{UserID: 3, Role: RoleMecanico, MFA: true}, time.Minute)
	if do(mfaTok) != 200 {
		t.Error("con MFA verificado debe permitir acceso")
	}
}

func TestOpenAPIAndSwaggerEndpoints(t *testing.T) {
	s := New(nil, Config{JWTSecret: []byte("test")}, nil)

	reqSpec := httptest.NewRequest("GET", "/api/openapi.yaml", nil)
	rrSpec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rrSpec, reqSpec)
	if rrSpec.Code != 200 || !bytes.Contains(rrSpec.Body.Bytes(), []byte("SIGO-Taller")) {
		t.Fatalf("openapi.yaml inválido: status=%d", rrSpec.Code)
	}

	reqDocs := httptest.NewRequest("GET", "/api/docs", nil)
	rrDocs := httptest.NewRecorder()
	s.Handler().ServeHTTP(rrDocs, reqDocs)
	if rrDocs.Code != 200 || !bytes.Contains(rrDocs.Body.Bytes(), []byte("SwaggerUIBundle")) {
		t.Fatalf("swagger docs inválido: status=%d", rrDocs.Code)
	}

	reqMissing := httptest.NewRequest("GET", "/api/no-existe", nil)
	rrMissing := httptest.NewRecorder()
	s.Handler().ServeHTTP(rrMissing, reqMissing)
	if rrMissing.Code != 404 {
		t.Fatalf("ruta desconocida esperaba 404, obtuvo %d", rrMissing.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(rrMissing.Body.Bytes(), &body); err != nil || body["error"] == "" {
		t.Errorf("respuesta JSON 404 inesperada: %s", rrMissing.Body.String())
	}
}

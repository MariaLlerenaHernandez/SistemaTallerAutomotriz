package api

import "testing"

func TestAislamientoEntreEmpresas(t *testing.T) {
	h, login := setupIntegration(t)
	adm := login("admin@sigotaller.com")

	// El login de la otra empresa necesita su slug.
	code, r, _ := testClient{t: t, h: h}.do("POST", "/auth/login", map[string]any{
		"email": "admin@tallerpacifico.com", "password": "Taller2026!", "tenant_slug": "pacifico",
	})
	expectCode(t, "login pacífico", code, 200, r)
	pac := testClient{t: t, h: h, tok: r["token"].(string)}

	c, r, _ := adm.do("GET", "/vehicles/1", nil)
	expectCode(t, "dueño lee su vehículo", c, 200, r)
	c, r, _ = pac.do("GET", "/vehicles/1", nil)
	expectCode(t, "lectura cruzada", c, 404, r)
	c, r, _ = pac.do("POST", "/vehicles", map[string]any{
		"customer_id": 1, "plate": "XXX-9999", "brand": "Kia", "model": "Rio", "year": 2022,
	})
	expectCode(t, "vehículo con cliente ajeno", c, 400, r)
	c, r, _ = pac.do("POST", "/cash/open", map[string]any{"branch_id": 1, "opening_amount": 5})
	expectCode(t, "caja en sucursal ajena", c, 400, r)
}

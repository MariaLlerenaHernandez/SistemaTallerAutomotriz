package domain

import (
	"testing"
	"time"
)

func TestOrderWorkflowTransitions(t *testing.T) {
	valid := [][2]string{
		{StatusIngresado, StatusEnDiagnostico},
		{StatusEnDiagnostico, StatusPresupuestoEnviado},
		{StatusPresupuestoEnviado, StatusAprobado},
		{StatusAprobado, StatusEnReparacion},
		{StatusEnReparacion, StatusControlCalidad},
		{StatusControlCalidad, StatusListoEntrega},
		{StatusListoEntrega, StatusEntregado},
	}
	for _, tc := range valid {
		if !CanTransition(tc[0], tc[1]) {
			t.Errorf("transición %s -> %s debería estar permitida", tc[0], tc[1])
		}
	}

	invalid := [][2]string{
		{StatusIngresado, StatusEntregado},
		{StatusEnDiagnostico, StatusListoEntrega},
		{StatusEntregado, StatusIngresado},
		{StatusCancelado, StatusEnDiagnostico},
		{StatusPresupuestoEnviado, StatusEnReparacion},
	}
	for _, tc := range invalid {
		if CanTransition(tc[0], tc[1]) {
			t.Errorf("transición %s -> %s NO debería estar permitida", tc[0], tc[1])
		}
	}

	if !IsValidOrderStatus(StatusEnReparacion) || IsValidOrderStatus("desconocido") {
		t.Error("validación de estados de orden falló")
	}
	if BlocksBay(StatusEntregado) || BlocksBay(StatusCancelado) || !BlocksBay(StatusEnReparacion) {
		t.Error("BlocksBay inconsistente")
	}
}

func TestOverlaps(t *testing.T) {
	t0 := time.Date(2026, 12, 4, 9, 0, 0, 0, time.UTC)
	if !Overlaps(t0, t0.Add(2*time.Hour), t0.Add(time.Hour), t0.Add(3*time.Hour)) {
		t.Error("intervalos solapados deben detectarse")
	}
	if Overlaps(t0, t0.Add(2*time.Hour), t0.Add(2*time.Hour), t0.Add(4*time.Hour)) {
		t.Error("intervalos contiguos [9,11) y [11,13) no se solapan")
	}
}

func TestComputeQuoteAndDiscount(t *testing.T) {
	items := []QuoteItem{
		{Qty: 1, UnitPrice: 100, PartCost: 0, DiscountPct: 10, Status: "aprobado"},
		{Qty: 2, UnitPrice: 50, PartCost: 25, DiscountPct: 0, Status: "propuesto"},
		{Qty: 1, UnitPrice: 80, PartCost: 40, DiscountPct: 0, Status: "rechazado"},
	}
	tot := ComputeQuote(items, 5)
	if tot.Subtotal != 200 || tot.ItemDiscounts != 10 || tot.PartsCost != 50 {
		t.Fatalf("totales inesperados: %+v", tot)
	}
	if tot.Total != 180.5 || tot.Approved != 85.5 {
		t.Fatalf("cálculo neto/aprobado inesperado: %+v", tot)
	}
	if !DiscountNeedsAuthorization(15, 10, "recepcion") {
		t.Error("descuento sobre el tope requiere admin")
	}
	if DiscountNeedsAuthorization(15, 10, "admin") {
		t.Error("admin puede autorizar descuentos mayores")
	}
}

func TestCommissions(t *testing.T) {
	sid := int64(5)
	rules := []CommissionRule{
		{RuleType: RulePercent, Value: 30},
		{RuleType: RuleNetPercent, Value: 50, ServiceID: &sid},
	}
	r, ok := PickRule(rules, 5)
	if !ok || r.RuleType != RuleNetPercent {
		t.Fatal("debe priorizar regla específica de servicio")
	}
	if c := Commission(r, 200, 80, 1); c != 60 {
		t.Errorf("comisión neta esperada 60, obtenida %.2f", c)
	}
	rGen, _ := PickRule(rules, 1)
	if c := Commission(rGen, 100, 0, 1); c != 30 {
		t.Errorf("comisión general esperada 30, obtenida %.2f", c)
	}
	if c := Commission(CommissionRule{RuleType: RuleFixed, Value: 15}, 100, 0, 2); c != 30 {
		t.Errorf("comisión fija esperada 30, obtenida %.2f", c)
	}
}

func TestNoteEditable(t *testing.T) {
	now := time.Now()
	if !NoteEditable(now.Add(-2*time.Hour), false, 24, now) {
		t.Error("nota reciente sin firmar es editable")
	}
	if NoteEditable(now.Add(-25*time.Hour), false, 24, now) {
		t.Error("nota fuera de plazo queda bloqueada")
	}
	if NoteEditable(now.Add(-time.Minute), true, 24, now) {
		t.Error("nota firmada queda bloqueada")
	}
}

func TestPlateAndAlerts(t *testing.T) {
	if NormalizePlate(" pba-4821 ") != "PBA-4821" {
		t.Error("normalización de placa")
	}
	if !ValidPlate("PBA-4821") || ValidPlate("AB") || ValidPlate("PBA 4821!") {
		t.Error("validación de placa")
	}
	alerts := VehicleAlerts(map[string]any{"brake_alert": true, "engine_light_alert": true, "critical_notes": "Revisar discos"})
	if len(alerts) != 3 {
		t.Errorf("alertas esperadas 3, obtenidas %v", alerts)
	}
}

func TestCashAndInvoice(t *testing.T) {
	if CashDifference(95, 100) != -5 {
		t.Error("faltante de caja")
	}
	if InvoiceStatus(100, 0) != "emitida" || InvoiceStatus(100, 40) != "parcial" || InvoiceStatus(100, 100) != "pagada" {
		t.Error("estado de factura")
	}
	k := AccessKey(time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC), "1790012345001", "001", "001", 25, 1, "12345678")
	if len(k) != 49 {
		t.Fatalf("clave de acceso debe tener 49 dígitos, tiene %d", len(k))
	}
	if Mod11(k[:48]) != int(k[48]-'0') {
		t.Error("dígito verificador inválido")
	}
}

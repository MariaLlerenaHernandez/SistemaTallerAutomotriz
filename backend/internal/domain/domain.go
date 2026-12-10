// Package domain contiene las reglas de negocio puras (sin E/S) de SIGO-Taller,
// de modo que puedan probarse de forma unitaria e independiente de la BD.
package domain

import (
	"fmt"
	"math"
	"strings"
	"time"
)

// Round2 redondea montos monetarios a 2 decimales (half away from zero).
func Round2(v float64) float64 {
	return math.Round(v*100) / 100
}

// ------------------------------------------------ Flujo de Órdenes de Servicio

const (
	StatusIngresado          = "ingresado"
	StatusEnDiagnostico      = "en_diagnostico"
	StatusPresupuestoEnviado = "presupuesto_enviado"
	StatusAprobado           = "aprobado"
	StatusEnReparacion       = "en_reparacion"
	StatusControlCalidad     = "control_calidad"
	StatusListoEntrega       = "listo_entrega"
	StatusEntregado          = "entregado"
	StatusCancelado          = "cancelado"
)

var orderTransitions = map[string][]string{
	StatusIngresado:          {StatusEnDiagnostico, StatusCancelado},
	StatusEnDiagnostico:      {StatusPresupuestoEnviado, StatusAprobado, StatusCancelado},
	StatusPresupuestoEnviado: {StatusAprobado, StatusEnDiagnostico, StatusCancelado},
	StatusAprobado:           {StatusEnReparacion, StatusCancelado},
	StatusEnReparacion:       {StatusControlCalidad, StatusPresupuestoEnviado, StatusCancelado},
	StatusControlCalidad:     {StatusListoEntrega, StatusEnReparacion},
	StatusListoEntrega:       {StatusEntregado},
	StatusEntregado:          {},
	StatusCancelado:          {},
}

// CanTransition indica si una orden puede pasar del estado from al estado to.
func CanTransition(from, to string) bool {
	for _, s := range orderTransitions[from] {
		if s == to {
			return true
		}
	}
	return false
}

// AllowedNextStatuses devuelve los siguientes estados válidos desde from.
func AllowedNextStatuses(from string) []string {
	next := orderTransitions[from]
	out := make([]string, len(next))
	copy(out, next)
	return out
}

// IsValidOrderStatus valida que el estado exista en el flujo del taller.
func IsValidOrderStatus(s string) bool {
	_, ok := orderTransitions[s]
	return ok
}

// Overlaps implementa RN-03 en memoria: intervalos semiabiertos [inicio, fin).
func Overlaps(aStart, aEnd, bStart, bEnd time.Time) bool {
	return aStart.Before(bEnd) && bStart.Before(aEnd)
}

// BlocksBay indica si una orden en ese estado ocupa físicamente la bahía.
func BlocksBay(status string) bool {
	return status != StatusEntregado && status != StatusCancelado
}

// --------------------------------------------------- Presupuestos / Cotizaciones

type QuoteItem struct {
	Qty         float64
	UnitPrice   float64
	PartCost    float64
	DiscountPct float64
	Status      string
}

type QuoteTotals struct {
	Subtotal      float64 `json:"subtotal"`
	ItemDiscounts float64 `json:"item_discounts"`
	QuoteDiscount float64 `json:"quote_discount"`
	Total         float64 `json:"total"`
	PartsCost     float64 `json:"parts_cost"`
	Approved      float64 `json:"approved_total"`
}

// ItemNet devuelve el valor neto de un ítem aplicando cantidad y descuento individual.
func ItemNet(qty, unitPrice, discountPct float64) float64 {
	if qty <= 0 {
		qty = 1
	}
	return Round2(qty * unitPrice * (1 - discountPct/100))
}

// ComputeQuote calcula los totales de una cotización.
// "Approved" suma únicamente los ítems autorizados por el cliente (aprobado, en_proceso o completado).
func ComputeQuote(items []QuoteItem, quoteDiscountPct float64) QuoteTotals {
	var t QuoteTotals
	var approvedNet float64
	for _, it := range items {
		if it.Status == "rechazado" {
			continue
		}
		qty := it.Qty
		if qty <= 0 {
			qty = 1
		}
		gross := Round2(qty * it.UnitPrice)
		net := ItemNet(qty, it.UnitPrice, it.DiscountPct)
		t.Subtotal += gross
		t.ItemDiscounts += gross - net
		t.PartsCost += Round2(qty * it.PartCost)
		if it.Status == "aprobado" || it.Status == "en_proceso" || it.Status == "completado" {
			approvedNet += net
		}
	}
	net := t.Subtotal - t.ItemDiscounts
	t.QuoteDiscount = Round2(net * quoteDiscountPct / 100)
	t.Total = Round2(net - t.QuoteDiscount)
	t.Approved = Round2(approvedNet * (1 - quoteDiscountPct/100))
	t.Subtotal = Round2(t.Subtotal)
	t.ItemDiscounts = Round2(t.ItemDiscounts)
	t.PartsCost = Round2(t.PartsCost)
	return t
}

// DiscountNeedsAuthorization aplica el tope de descuento sin autorización.
func DiscountNeedsAuthorization(discountPct, maxPct float64, role string) bool {
	return discountPct > maxPct && role != "admin"
}

// --------------------------------------------------------- Comisiones Mecánicos

const (
	RulePercent    = "porcentaje"
	RuleFixed      = "fijo"
	RuleNetPercent = "porcentaje_neto"
)

type CommissionRule struct {
	RuleType  string
	Value     float64
	ServiceID *int64
}

// Commission calcula la comisión de un mecánico por servicio ejecutado.
//   - porcentaje:      gross × value%
//   - fijo:            value × cantidad
//   - porcentaje_neto: (gross − costo de repuestos/terceros) × value%
func Commission(rule CommissionRule, gross, costs, qty float64) float64 {
	switch rule.RuleType {
	case RulePercent:
		return Round2(gross * rule.Value / 100)
	case RuleFixed:
		if qty <= 0 {
			qty = 1
		}
		return Round2(rule.Value * qty)
	case RuleNetPercent:
		base := gross - costs
		if base < 0 {
			base = 0
		}
		return Round2(base * rule.Value / 100)
	}
	return 0
}

// PickRule elige la regla específica del servicio o, en su defecto, la general del mecánico.
func PickRule(rules []CommissionRule, serviceID int64) (CommissionRule, bool) {
	var general *CommissionRule
	for i := range rules {
		r := rules[i]
		if r.ServiceID != nil && *r.ServiceID == serviceID {
			return r, true
		}
		if r.ServiceID == nil && general == nil {
			general = &rules[i]
		}
	}
	if general != nil {
		return *general, true
	}
	return CommissionRule{}, false
}

// ------------------------------------------------------ Notas Técnicas (RN-01)

// NoteEditable indica si una nota técnica aún admite edición de contenido.
func NoteEditable(createdAt time.Time, signed bool, lockHours int, now time.Time) bool {
	if signed {
		return false
	}
	return now.Before(createdAt.Add(time.Duration(lockHours) * time.Hour))
}

// ------------------------------------------------- Alertas Mecánicas y Placas

// NormalizePlate estandariza una placa vehicular en mayúsculas sin espacios laterales.
func NormalizePlate(plate string) string {
	return strings.ToUpper(strings.TrimSpace(plate))
}

// ValidPlate valida un formato básico de placa (5 a 10 caracteres alfanuméricos o guion).
func ValidPlate(plate string) bool {
	p := NormalizePlate(plate)
	if len(p) < 5 || len(p) > 10 {
		return false
	}
	for _, r := range p {
		isAlnum := (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
		if !isAlnum && r != '-' {
			return false
		}
	}
	return true
}

// VehicleAlerts traduce los indicadores críticos del vehículo a alertas visibles.
func VehicleAlerts(v map[string]any) []string {
	flags := []struct{ key, label string }{
		{"brake_alert", "Alerta de frenos"},
		{"oil_leak_alert", "Fuga de aceite detectada"},
		{"engine_light_alert", "Check Engine activo"},
		{"warranty_active", "Vehículo en garantía"},
	}
	var out []string
	for _, f := range flags {
		if b, ok := v[f.key].(bool); ok && b {
			out = append(out, f.label)
		}
	}
	if notes, ok := v["critical_notes"].(string); ok && strings.TrimSpace(notes) != "" {
		out = append(out, "Observación crítica: "+strings.TrimSpace(notes))
	}
	return out
}

// ---------------------------------------------------------- Caja ciega (RN-02)

// CashDifference devuelve sobrante (+) o faltante (−) del cierre.
func CashDifference(counted, expected float64) float64 {
	return Round2(counted - expected)
}

// ------------------------------------------------------ Facturación electrónica

// AccessKey genera una clave de acceso de 49 dígitos con dígito verificador módulo 11.
func AccessKey(issued time.Time, taxID string, establishment, point string, seq int64, environment int, numericCode string) string {
	base := fmt.Sprintf("%s01%s%d%s%s%09d%s1", issued.Format("02012006"), padLeft(taxID, 13), environment,
		padLeft(establishment, 3), padLeft(point, 3), seq, padLeft(numericCode, 8))
	return base + fmt.Sprint(Mod11(base))
}

// Mod11 calcula el dígito verificador con pesos 2..7.
func Mod11(digits string) int {
	sum, w := 0, 2
	for i := len(digits) - 1; i >= 0; i-- {
		sum += int(digits[i]-'0') * w
		w++
		if w > 7 {
			w = 2
		}
	}
	d := 11 - sum%11
	switch d {
	case 11:
		return 0
	case 10:
		return 1
	}
	return d
}

func padLeft(s string, n int) string {
	if len(s) >= n {
		return s[len(s)-n:]
	}
	return strings.Repeat("0", n-len(s)) + s
}

// InvoiceStatus deriva el estado de una factura a partir de lo pagado.
func InvoiceStatus(total, paid float64) string {
	switch {
	case paid <= 0:
		return "emitida"
	case paid+0.005 >= total:
		return "pagada"
	default:
		return "parcial"
	}
}

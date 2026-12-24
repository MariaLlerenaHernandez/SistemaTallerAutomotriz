package api

import (
	_ "embed"
	"fmt"
	"net/http"
)

//go:embed openapi.yaml
var openAPISpec []byte

const swaggerHTML = `<!doctype html><html lang="es"><head><meta charset="utf-8"><title>SIGO-Taller · API</title>
<link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5.17.14/swagger-ui.css"></head>
<body><div id="ui"></div><script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5.17.14/swagger-ui-bundle.js"></script>
<script>SwaggerUIBundle({url:'/api/openapi.yaml',dom_id:'#ui',persistAuthorization:true});</script></body></html>`

func (s *Server) routes() {
	const (
		A = RoleAdmin
		R = RoleRecepcion
		M = RoleMecanico
		B = RoleBodeguero
		U = RoleAuditor
	)
	h := s.handle

	// Salud y documentación
	s.mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		redisState := "off"
		if s.bus != nil && s.bus.Enabled() {
			redisState = "up"
			if err := s.bus.Ping(r.Context()); err != nil {
				redisState = "down"
			}
		}
		body := fmt.Sprintf(`{"status":"ok","service":"sigo-taller-api","version":"1.3.0","redis":"%s"}`, redisState)
		if s.db != nil {
			if err := s.db.Ping(r.Context()); err != nil {
				w.WriteHeader(503)
				_, _ = w.Write([]byte(`{"status":"db_down"}`))
				return
			}
		}
		_, _ = w.Write([]byte(body))
	})
	s.mux.HandleFunc("GET /api/openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/yaml")
		_, _ = w.Write(openAPISpec)
	})
	s.mux.HandleFunc("GET /api/docs", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(swaggerHTML))
	})

	// Autenticación y MFA (RNF-05)
	h("GET /api/tenants", s.listTenants, public(), entity("tenant"))
	h("POST /api/auth/login", s.login, public(), entity("auth"))
	h("POST /api/auth/mfa/verify", s.loginMFA, public(), entity("auth"))
	h("GET /api/auth/me", s.me)
	h("POST /api/auth/change-password", s.changePassword, entity("auth"))
	h("POST /api/auth/mfa/setup", s.mfaSetup, entity("mfa"))
	h("POST /api/auth/mfa/enable", s.mfaEnable, entity("mfa"))
	h("POST /api/auth/mfa/disable", s.mfaDisable, entity("mfa"))

	// Administración y catálogos
	h("GET /api/settings/public", s.getPublicSettings)
	h("GET /api/settings", s.listSettings, roles(A))
	h("PUT /api/settings", s.updateSettings, roles(A), entity("settings"))
	h("GET /api/users", s.listUsers, roles(A))
	h("POST /api/users", s.createUser, roles(A), entity("usuario"))
	h("PUT /api/users/{id}", s.updateUser, roles(A), entity("usuario"))
	h("POST /api/users/{id}/reset-password", s.resetUserPassword, roles(A), entity("usuario"))
	h("GET /api/staff", s.listStaff)
	h("GET /api/catalog/{name}", s.listCatalog)
	h("POST /api/catalog/{name}", s.saveCatalog, roles(A), entity("catalogo"))
	h("PUT /api/catalog/{name}/{id}", s.saveCatalog, roles(A), entity("catalogo"))
	h("GET /api/audit", s.listAudit, roles(A, U), entity("auditoria"))
	h("GET /api/admin/backup", s.backup, roles(A), entity("respaldo"))
	h("GET /api/admin/telemetry", s.telemetryReport, roles(A, U), entity("telemetria"))

	// Clientes y Vehículos (RF-01, RF-02)
	h("GET /api/customers", s.listCustomers)
	h("POST /api/customers", s.createCustomer, roles(A, R), entity("cliente"))
	h("GET /api/customers/{id}", s.getCustomer, entity("cliente"))
	h("PUT /api/customers/{id}", s.updateCustomer, roles(A, R), entity("cliente"))

	h("GET /api/vehicles", s.listVehicles)
	h("POST /api/vehicles", s.createVehicle, roles(A, R, M), entity("vehiculo"))
	h("GET /api/vehicles/{id}", s.getVehicle, entity("vehiculo"), auditRead())
	h("PUT /api/vehicles/{id}", s.updateVehicle, roles(A, R, M), entity("vehiculo"))
	h("GET /api/vehicles/{id}/orders", s.vehicleOrders)
	h("GET /api/vehicles/{id}/files", s.listVehicleFiles, with(sensitive("archivo"), roles(A, R, M, B))...)
	h("POST /api/vehicles/{id}/files", s.uploadVehicleFile, with(sensitive("archivo"), roles(R, M, B))...)
	h("GET /api/files/{id}", s.downloadVehicleFile, with(sensitive("archivo"), roles(A, R, M, B))...)

	// Órdenes de Servicio Técnico, Bahías y Flujo de Estados (RF-03..RF-06, RN-03)
	h("GET /api/orders", s.listOrders)
	h("POST /api/orders", s.createOrder, roles(A, R, M), entity("orden_servicio"))
	h("GET /api/orders/{id}", s.getOrder, entity("orden_servicio"), auditRead())
	h("PUT /api/orders/{id}", s.updateOrder, roles(A, R, M), entity("orden_servicio"))
	h("POST /api/orders/{id}/status", s.changeOrderStatus, roles(A, R, M, B), entity("orden_servicio"))
	h("GET /api/orders/{id}/log", s.orderLog, entity("orden_servicio"))
	h("GET /api/orders/{id}/checklists", s.listChecklists, with(sensitive("inspeccion"), roles(A, R, M))...)
	h("POST /api/orders/{id}/checklists", s.createChecklist, with(sensitive("inspeccion"), roles(A, M))...)
	h("GET /api/orders/{id}/notes", s.listTechNotes, with(sensitive("nota_tecnica"), roles(A, R, M))...)
	h("POST /api/orders/{id}/notes", s.createTechNote, with(sensitive("nota_tecnica"), roles(A, M))...)
	h("PUT /api/notes/{id}", s.updateTechNote, with(sensitive("nota_tecnica"), roles(A, M))...)
	h("POST /api/notes/{id}/sign", s.signTechNote, with(sensitive("nota_tecnica"), roles(A, M))...)

	// Notificaciones y seguimiento
	h("GET /api/notifications", s.listNotifications, roles(A, R))
	h("POST /api/notifications/run", s.runFollowUpsNow, roles(A), entity("notificacion"))

	// Presupuestos / Cotizaciones y Aprobaciones (RF-07, RF-08)
	h("GET /api/orders/{id}/quotes", s.listQuotes, with(sensitive("presupuesto"), roles(A, R, M, U))...)
	h("POST /api/orders/{id}/quotes", s.createQuote, with(sensitive("presupuesto"), roles(A, R, M))...)
	h("GET /api/orders/{id}/billable", s.billableItems, roles(A, R, U), entity("presupuesto"))
	h("GET /api/quotes/{id}", s.getQuote, with(sensitive("presupuesto"), roles(A, R, M, U))...)
	h("PUT /api/quotes/{id}", s.updateQuote, with(sensitive("presupuesto"), roles(A, R, M))...)
	h("POST /api/quotes/{id}/items", s.addQuoteItem, with(sensitive("presupuesto"), roles(A, R, M))...)
	h("DELETE /api/quote-items/{id}", s.deleteQuoteItem, with(sensitive("presupuesto"), roles(A, R, M))...)
	h("POST /api/quotes/{id}/send", s.sendQuote, with(sensitive("presupuesto"), roles(A, R, M))...)
	h("POST /api/quotes/{id}/otp", s.sendQuoteOTP, with(sensitive("presupuesto"), roles(A, R))...)
	h("POST /api/quotes/{id}/approve", s.approveQuote, with(sensitive("presupuesto"), roles(A, R))...)
	h("POST /api/quote-items/{id}/complete", s.completeQuoteItem, with(sensitive("presupuesto"), roles(A, M, B))...)

	// Inventario de Repuestos y Kardex (RF-14)
	h("GET /api/parts", s.listParts, roles(A, R, M, B, U))
	h("POST /api/parts", s.createPart, roles(A, B), entity("repuesto"))
	h("PUT /api/parts/{id}", s.updatePart, roles(A, B), entity("repuesto"))
	h("POST /api/parts/{id}/movements", s.createStockMovement, roles(A, B, M), entity("movimiento_stock"))
	h("GET /api/stock-movements", s.listStockMovements, roles(A, M, B, U))
	h("GET /api/services/{id}/kit", s.getServiceKit)
	h("PUT /api/services/{id}/kit", s.saveServiceKit, roles(A, B), entity("kit_repuestos"))

	// Facturación, Caja Ciega y Comisiones (RF-12, RF-13, RN-02)
	h("GET /api/invoices", s.listInvoices, roles(A, R, U))
	h("POST /api/invoices", s.createInvoice, roles(A, R), entity("factura"))
	h("GET /api/invoices/{id}", s.getInvoice, roles(A, R, U), entity("factura"))
	h("POST /api/invoices/{id}/payments", s.addPayment, roles(A, R), entity("pago"))
	h("POST /api/invoices/{id}/void", s.voidInvoice, roles(A), entity("factura"))
	h("GET /api/cash/current", s.currentCash, roles(A, R))
	h("POST /api/cash/open", s.openCash, roles(A, R), entity("caja"))
	h("POST /api/cash/close", s.closeCash, roles(A, R), entity("caja"))
	h("GET /api/cash/sessions", s.listCashSessions, roles(A, R, U))
	h("GET /api/commissions/rules", s.listCommissionRules, roles(A, U))
	h("POST /api/commissions/rules", s.saveCommissionRule, roles(A), entity("regla_comision"))
	h("PUT /api/commissions/rules/{id}", s.saveCommissionRule, roles(A), entity("regla_comision"))
	h("GET /api/commissions/report", s.commissionReport, roles(A, M, U))
	h("GET /api/commissions/settlements", s.listSettlements, roles(A, M, U))
	h("POST /api/commissions/settlements", s.createSettlement, roles(A, U), entity("liquidacion"))

	// Reportes operativos
	h("GET /api/reports/dashboard", s.dashboard)
	h("GET /api/reports/revenue", s.revenueReport, roles(A, U))
	h("GET /api/reports/orders", s.ordersReport, roles(A, R, M, U))
	h("GET /api/reports/inventory", s.inventoryReport, roles(A, B, U))

	s.mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":"Recurso inexistente"}`))
	})
}

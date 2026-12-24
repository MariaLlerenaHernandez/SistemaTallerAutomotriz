package api

import (
	"context"
	"fmt"
	"strings"
	"time"

	"sigo-taller/internal/db"
	"sigo-taller/internal/domain"
	"sigo-taller/internal/security"
)

func (s *Server) listInvoices(c *Ctx) error {
	rows, err := db.Rows(c.Context(), s.db, `
		SELECT inv.*, c.full_name AS customer_name, o.order_number
		  FROM invoices inv
		  JOIN customers c ON c.id = inv.customer_id
		  LEFT JOIN service_orders o ON o.id = inv.order_id
		 ORDER BY inv.id DESC LIMIT $1`, c.QueryInt("limit", 100))
	if err != nil {
		return err
	}
	return c.OK(rows)
}

func (s *Server) loadInvoice(ctx context.Context, id int64) (map[string]any, error) {
	inv, err := db.Row(ctx, s.db, `
		SELECT inv.*, c.full_name AS customer_name, c.document_number, o.order_number
		  FROM invoices inv
		  JOIN customers c ON c.id = inv.customer_id
		  LEFT JOIN service_orders o ON o.id = inv.order_id
		 WHERE inv.id = $1`, id)
	if err != nil {
		return nil, err
	}
	items, err := db.Rows(ctx, s.db, `SELECT * FROM invoice_items WHERE invoice_id = $1 ORDER BY id`, id)
	if err != nil {
		return nil, err
	}
	pays, err := db.Rows(ctx, s.db, `
		SELECT p.*, u.full_name AS received_by_name
		  FROM payments p LEFT JOIN users u ON u.id = p.received_by
		 WHERE p.invoice_id = $1 ORDER BY p.id`, id)
	if err != nil {
		return nil, err
	}
	inv["items"] = items
	inv["payments"] = pays
	return inv, nil
}

func (s *Server) getInvoice(c *Ctx) error {
	id, err := c.PathID("id")
	if err != nil {
		return err
	}
	inv, err := s.loadInvoice(c.Context(), id)
	if err != nil {
		return err
	}
	return c.OK(inv)
}

type paymentReq struct {
	Method    string  `json:"method"`
	Amount    float64 `json:"amount"`
	Reference string  `json:"reference"`
}

type invoiceItemReq struct {
	QuoteItemID    *int64  `json:"quote_item_id"`
	Description    string  `json:"description"`
	Qty            float64 `json:"qty"`
	UnitPrice      float64 `json:"unit_price"`
	DiscountAmount float64 `json:"discount_amount"`
}

func (s *Server) openSessionID(ctx context.Context, q db.Querier, userID int64) (int64, error) {
	row, err := db.Row(ctx, q, `SELECT id FROM cash_sessions WHERE user_id = $1 AND status = 'abierta'`, userID)
	if err != nil {
		return 0, nil
	}
	return i64(row["id"]), nil
}

func (s *Server) createInvoice(c *Ctx) error {
	var req struct {
		CustomerID    int64            `json:"customer_id"`
		OrderID       *int64           `json:"order_id"`
		BranchID      int64            `json:"branch_id"`
		TaxRate       *float64         `json:"tax_rate"`
		MarkDelivered bool             `json:"mark_delivered"`
		Items         []invoiceItemReq `json:"items"`
		Payments      []paymentReq     `json:"payments"`
	}
	if err := c.Bind(&req); err != nil {
		return err
	}
	if req.CustomerID <= 0 || len(req.Items) == 0 {
		return badRequest("Cliente y al menos un ítem son obligatorios")
	}
	if req.BranchID <= 0 {
		req.BranchID = 1
	}
	taxRate := s.settings.Float(c.User.TenantID, "taller_iva", 15)
	if req.TaxRate != nil {
		taxRate = *req.TaxRate
	}

	var subtotal, discountTotal float64
	for i := range req.Items {
		if req.Items[i].Qty <= 0 {
			req.Items[i].Qty = 1
		}
		subtotal += domain.Round2(req.Items[i].Qty * req.Items[i].UnitPrice)
		discountTotal += domain.Round2(req.Items[i].DiscountAmount)
	}
	net := domain.Round2(subtotal - discountTotal)
	if net < 0 {
		net = 0
	}
	taxTotal := domain.Round2(net * taxRate / 100)
	total := domain.Round2(net + taxTotal)

	var invID int64
	err := s.inTx(c.Context(), func(q db.Querier) error {
		var seq int64
		if err := q.QueryRow(c.Context(), `SELECT nextval('invoice_seq')`).Scan(&seq); err != nil {
			return err
		}
		invNum := fmt.Sprintf("001-001-%09d", seq)
		accKey := domain.AccessKey(time.Now(), s.settings.Get(c.User.TenantID, "taller_ruc"), "001", "001", seq, 1, security.RandomDigits(8))
		sessID, _ := s.openSessionID(c.Context(), q, c.User.UserID)
		var cashArg any
		if sessID > 0 {
			cashArg = sessID
		}
		row, err := db.Row(c.Context(), q, `
			INSERT INTO invoices (invoice_number, access_key, customer_id, order_id, branch_id, cash_session_id,
			                      subtotal, discount_total, tax_rate, tax_total, total, issued_by)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12) RETURNING id`,
			invNum, accKey, req.CustomerID, req.OrderID, req.BranchID, cashArg,
			domain.Round2(subtotal), domain.Round2(discountTotal), taxRate, taxTotal, total, c.User.UserID)
		if err != nil {
			return err
		}
		invID = i64(row["id"])
		for _, it := range req.Items {
			lineTotal := domain.Round2(it.Qty*it.UnitPrice - it.DiscountAmount)
			if _, err := q.Exec(c.Context(), `
				INSERT INTO invoice_items (invoice_id, quote_item_id, description, qty, unit_price, discount_amount, total)
				VALUES ($1,$2,$3,$4,$5,$6,$7)`,
				invID, it.QuoteItemID, it.Description, it.Qty, it.UnitPrice, it.DiscountAmount, lineTotal); err != nil {
				return err
			}
		}
		if len(req.Payments) > 0 {
			paid, err := s.insertPayments(c.Context(), q, c, invID, total, req.Payments)
			if err != nil {
				return err
			}
			_, err = q.Exec(c.Context(), `UPDATE invoices SET paid_total=$2, status=$3 WHERE id=$1`,
				invID, paid, domain.InvoiceStatus(total, paid))
			if err != nil {
				return err
			}
		}
		if req.MarkDelivered && req.OrderID != nil {
			ord, err := db.Row(c.Context(), q, `SELECT status FROM service_orders WHERE id = $1 FOR UPDATE`, *req.OrderID)
			if err == nil && domain.CanTransition(str(ord["status"]), domain.StatusEntregado) {
				_, _ = q.Exec(c.Context(), `UPDATE service_orders SET status='entregado', delivered_at=now(), updated_at=now() WHERE id=$1`, *req.OrderID)
				_, _ = q.Exec(c.Context(), `INSERT INTO order_status_log (order_id, from_status, to_status, note, changed_by) VALUES ($1,$2,'entregado','Entregado al facturar',$3)`,
					*req.OrderID, ord["status"], c.User.UserID)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	inv, err := s.loadInvoice(c.Context(), invID)
	if err != nil {
		return err
	}
	return c.Created(inv)
}

func (s *Server) insertPayments(ctx context.Context, q db.Querier, c *Ctx, invoiceID int64, balance float64, pays []paymentReq) (float64, error) {
	sessID, _ := s.openSessionID(ctx, q, c.User.UserID)
	var cashArg any
	if sessID > 0 {
		cashArg = sessID
	}
	var sum float64
	for _, p := range pays {
		if p.Amount <= 0 {
			return 0, badRequest("El monto del pago debe ser mayor a cero")
		}
		if p.Method == "efectivo" && cashArg == nil {
			return 0, conflict("Debe abrir caja antes de recibir pagos en efectivo")
		}
		sum = domain.Round2(sum + p.Amount)
		if sum > balance+0.01 {
			return 0, badRequest("La suma de pagos supera el saldo pendiente de la factura")
		}
		if _, err := q.Exec(ctx, `
			INSERT INTO payments (invoice_id, cash_session_id, method, amount, reference, received_by)
			VALUES ($1,$2,$3,$4,$5,$6)`,
			invoiceID, cashArg, p.Method, p.Amount, emptyToNil(p.Reference), c.User.UserID); err != nil {
			return 0, err
		}
	}
	return sum, nil
}

func (s *Server) addPayment(c *Ctx) error {
	id, err := c.PathID("id")
	if err != nil {
		return err
	}
	var req paymentReq
	if err := c.Bind(&req); err != nil {
		return err
	}
	err = s.inTx(c.Context(), func(q db.Querier) error {
		inv, err := db.Row(c.Context(), q, `SELECT total, paid_total, status FROM invoices WHERE id = $1 FOR UPDATE`, id)
		if err != nil {
			return err
		}
		if str(inv["status"]) == "anulada" {
			return conflict("No se pueden registrar pagos en una factura anulada")
		}
		total := num(inv["total"])
		paid := num(inv["paid_total"])
		added, err := s.insertPayments(c.Context(), q, c, id, domain.Round2(total-paid), []paymentReq{req})
		if err != nil {
			return err
		}
		newPaid := domain.Round2(paid + added)
		_, err = q.Exec(c.Context(), `UPDATE invoices SET paid_total=$2, status=$3 WHERE id=$1`,
			id, newPaid, domain.InvoiceStatus(total, newPaid))
		return err
	})
	if err != nil {
		return err
	}
	return s.getInvoice(c)
}

func (s *Server) voidInvoice(c *Ctx) error {
	id, err := c.PathID("id")
	if err != nil {
		return err
	}
	var req struct {
		Reason string `json:"reason"`
	}
	if err := c.Bind(&req); err != nil {
		return err
	}
	if strings.TrimSpace(req.Reason) == "" {
		return badRequest("Debe indicar el motivo de anulación")
	}
	res, err := s.db.Exec(c.Context(), `
		UPDATE invoices SET status='anulada', void_reason=$2, voided_at=now() WHERE id=$1 AND status <> 'anulada'`,
		id, strings.TrimSpace(req.Reason))
	if err != nil {
		return err
	}
	if res.RowsAffected() == 0 {
		return conflict("La factura no existe o ya fue anulada")
	}
	return s.getInvoice(c)
}

// ------------------------------------------------------ Caja ciega (RN-02)

func (s *Server) currentCash(c *Ctx) error {
	row, err := db.Row(c.Context(), s.db, `
		SELECT id, user_id, branch_id, opened_at, opening_amount, status, notes
		  FROM cash_sessions WHERE user_id = $1 AND status = 'abierta'`, c.User.UserID)
	if err != nil {
		return c.OK(map[string]any{"open": false})
	}
	row["open"] = true
	return c.OK(row)
}

func (s *Server) openCash(c *Ctx) error {
	var req struct {
		BranchID      int64   `json:"branch_id"`
		OpeningAmount float64 `json:"opening_amount"`
		Notes         string  `json:"notes"`
	}
	if err := c.Bind(&req); err != nil {
		return err
	}
	if req.BranchID <= 0 {
		req.BranchID = 1
	}
	row, err := db.Row(c.Context(), s.db, `
		INSERT INTO cash_sessions (user_id, branch_id, opening_amount, notes)
		VALUES ($1,$2,$3,$4) RETURNING *`, c.User.UserID, req.BranchID, req.OpeningAmount, emptyToNil(req.Notes))
	if err != nil {
		return err
	}
	return c.Created(row)
}

func (s *Server) closeCash(c *Ctx) error {
	var req struct {
		CountedAmount float64 `json:"counted_amount"`
		Notes         string  `json:"notes"`
	}
	if err := c.Bind(&req); err != nil {
		return err
	}
	var out map[string]any
	err := s.inTx(c.Context(), func(q db.Querier) error {
		sess, err := db.Row(c.Context(), q, `SELECT * FROM cash_sessions WHERE user_id = $1 AND status = 'abierta' FOR UPDATE`, c.User.UserID)
		if err != nil {
			return conflict("No tiene una caja abierta")
		}
		var cashSales float64
		if err := q.QueryRow(c.Context(), `
			SELECT COALESCE(SUM(amount), 0) FROM payments WHERE cash_session_id = $1 AND method = 'efectivo'`,
			sess["id"]).Scan(&cashSales); err != nil {
			return err
		}
		expected := domain.Round2(num(sess["opening_amount"]) + cashSales)
		diff := domain.CashDifference(req.CountedAmount, expected)
		out, err = db.Row(c.Context(), q, `
			UPDATE cash_sessions
			   SET status='cerrada', closed_at=now(), counted_amount=$2, expected_amount=$3, difference=$4, notes=COALESCE($5, notes)
			 WHERE id=$1 RETURNING *`, sess["id"], req.CountedAmount, expected, diff, emptyToNil(req.Notes))
		return err
	})
	if err != nil {
		return err
	}
	return c.OK(out)
}

func (s *Server) listCashSessions(c *Ctx) error {
	rows, err := db.Rows(c.Context(), s.db, `
		SELECT cs.*, u.full_name AS user_name, br.name AS branch_name
		  FROM cash_sessions cs
		  JOIN users u ON u.id = cs.user_id
		  JOIN branches br ON br.id = cs.branch_id
		 ORDER BY cs.id DESC LIMIT $1`, c.QueryInt("limit", 50))
	if err != nil {
		return err
	}
	return c.OK(rows)
}

// ------------------------------------------------------ Comisiones mecánicos

func (s *Server) listCommissionRules(c *Ctx) error {
	rows, err := db.Rows(c.Context(), s.db, `
		SELECT cr.*, u.full_name AS mechanic_name, sc.name AS service_name
		  FROM commission_rules cr
		  JOIN users u ON u.id = cr.mechanic_id
		  LEFT JOIN service_catalog sc ON sc.id = cr.service_id
		 ORDER BY cr.id`)
	if err != nil {
		return err
	}
	return c.OK(rows)
}

func (s *Server) saveCommissionRule(c *Ctx) error {
	idStr := c.R.PathValue("id")
	var req struct {
		MechanicID int64   `json:"mechanic_id"`
		ServiceID  *int64  `json:"service_id"`
		RuleType   string  `json:"rule_type"`
		Value      float64 `json:"value"`
		Active     *bool   `json:"active"`
	}
	if err := c.Bind(&req); err != nil {
		return err
	}
	active := true
	if req.Active != nil {
		active = *req.Active
	}
	var row map[string]any
	var err error
	if idStr == "" {
		row, err = db.Row(c.Context(), s.db, `
			INSERT INTO commission_rules (mechanic_id, service_id, rule_type, value, active)
			VALUES ($1,$2,$3,$4,$5) RETURNING *`, req.MechanicID, req.ServiceID, req.RuleType, req.Value, active)
	} else {
		id, e := c.PathID("id")
		if e != nil {
			return e
		}
		row, err = db.Row(c.Context(), s.db, `
			UPDATE commission_rules SET mechanic_id=$2, service_id=$3, rule_type=$4, value=$5, active=$6 WHERE id=$1 RETURNING *`,
			id, req.MechanicID, req.ServiceID, req.RuleType, req.Value, active)
	}
	if err != nil {
		return err
	}
	return c.OK(row)
}

func (s *Server) commissionReport(c *Ctx) error {
	from, to := c.rangeOrMonth()
	mechID := c.QueryInt("mechanic_id", 0)
	if c.Is(RoleMecanico) {
		mechID = c.User.UserID
	}
	rulesRows, err := db.Rows(c.Context(), s.db, `SELECT * FROM commission_rules WHERE active`)
	if err != nil {
		return err
	}
	byMech := map[int64][]domain.CommissionRule{}
	for _, r := range rulesRows {
		var sid *int64
		if r["service_id"] != nil {
			v := i64(r["service_id"])
			sid = &v
		}
		byMech[i64(r["mechanic_id"])] = append(byMech[i64(r["mechanic_id"])], domain.CommissionRule{
			RuleType: str(r["rule_type"]), Value: num(r["value"]), ServiceID: sid,
		})
	}
	items, err := db.Rows(c.Context(), s.db, `
		SELECT qi.id, qi.service_id, qi.description, qi.qty, qi.unit_price, qi.part_cost, qi.discount_pct,
		       o.mechanic_id, u.full_name AS mechanic_name, qi.completed_at
		  FROM quote_items qi
		  JOIN quotes q ON q.id = qi.quote_id
		  JOIN service_orders o ON o.id = q.order_id
		  JOIN users u ON u.id = o.mechanic_id
		 WHERE qi.status = 'completado'
		   AND qi.completed_at >= $1::date AND qi.completed_at < ($2::date + interval '1 day')
		   AND ($3 = 0 OR o.mechanic_id = $3)
		 ORDER BY o.mechanic_id, qi.completed_at`, from, to, mechID)
	if err != nil {
		return err
	}
	summaries := map[int64]map[string]any{}
	for _, it := range items {
		mid := i64(it["mechanic_id"])
		sum, ok := summaries[mid]
		if !ok {
			sum = map[string]any{
				"mechanic_id": mid, "mechanic_name": it["mechanic_name"],
				"gross_total": 0.0, "commission_total": 0.0, "items_count": 0,
			}
			summaries[mid] = sum
		}
		gross := domain.ItemNet(num(it["qty"]), num(it["unit_price"]), num(it["discount_pct"]))
		costs := domain.Round2(num(it["qty"]) * num(it["part_cost"]))
		var sid int64
		if it["service_id"] != nil {
			sid = i64(it["service_id"])
		}
		var comm float64
		if rule, found := domain.PickRule(byMech[mid], sid); found {
			comm = domain.Commission(rule, gross, costs, num(it["qty"]))
		}
		sum["gross_total"] = domain.Round2(sum["gross_total"].(float64) + gross)
		sum["commission_total"] = domain.Round2(sum["commission_total"].(float64) + comm)
		sum["items_count"] = sum["items_count"].(int) + 1
	}
	out := make([]map[string]any, 0, len(summaries))
	for _, v := range summaries {
		out = append(out, v)
	}
	return c.OK(map[string]any{"from": from, "to": to, "mechanics": out})
}

func (s *Server) listSettlements(c *Ctx) error {
	rows, err := db.Rows(c.Context(), s.db, `
		SELECT cs.*, u.full_name AS mechanic_name
		  FROM commission_settlements cs JOIN users u ON u.id = cs.mechanic_id
		 ORDER BY cs.id DESC`)
	if err != nil {
		return err
	}
	return c.OK(rows)
}

func (s *Server) createSettlement(c *Ctx) error {
	var req struct {
		MechanicID      int64   `json:"mechanic_id"`
		PeriodStart     string  `json:"period_start"`
		PeriodEnd       string  `json:"period_end"`
		GrossTotal      float64 `json:"gross_total"`
		CommissionTotal float64 `json:"commission_total"`
		ItemsCount      int     `json:"items_count"`
	}
	if err := c.Bind(&req); err != nil {
		return err
	}
	row, err := db.Row(c.Context(), s.db, `
		INSERT INTO commission_settlements (mechanic_id, period_start, period_end, gross_total, commission_total, items_count, created_by)
		VALUES ($1,$2::date,$3::date,$4,$5,$6,$7) RETURNING *`,
		req.MechanicID, req.PeriodStart, req.PeriodEnd, req.GrossTotal, req.CommissionTotal, req.ItemsCount, c.User.UserID)
	if err != nil {
		return err
	}
	return c.Created(row)
}

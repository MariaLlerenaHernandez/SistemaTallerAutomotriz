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

func (s *Server) loadQuote(ctx context.Context, q db.Querier, id int64) (map[string]any, error) {
	quote, err := db.Row(ctx, q, `
		SELECT q.*, u.full_name AS created_by_name, o.order_number, o.vehicle_id
		  FROM quotes q
		  JOIN service_orders o ON o.id = q.order_id
		  LEFT JOIN users u ON u.id = q.created_by
		 WHERE q.id = $1`, id)
	if err != nil {
		return nil, err
	}
	items, err := db.Rows(ctx, q, `
		SELECT qi.*, sc.name AS service_name, p.name AS part_name, p.sku AS part_sku
		  FROM quote_items qi
		  LEFT JOIN service_catalog sc ON sc.id = qi.service_id
		  LEFT JOIN parts p ON p.id = qi.part_id
		 WHERE qi.quote_id = $1 ORDER BY qi.id`, id)
	if err != nil {
		return nil, err
	}
	var domItems []domain.QuoteItem
	for _, it := range items {
		domItems = append(domItems, domain.QuoteItem{
			Qty: num(it["qty"]), UnitPrice: num(it["unit_price"]),
			PartCost: num(it["part_cost"]), DiscountPct: num(it["discount_pct"]), Status: str(it["status"]),
		})
	}
	quote["items"] = items
	quote["totals"] = domain.ComputeQuote(domItems, num(quote["discount_pct"]))
	return quote, nil
}

func (s *Server) listQuotes(c *Ctx) error {
	orderID, err := c.PathID("id")
	if err != nil {
		return err
	}
	rows, err := db.Rows(c.Context(), s.db, `SELECT id FROM quotes WHERE order_id = $1 ORDER BY id DESC`, orderID)
	if err != nil {
		return err
	}
	out := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		q, err := s.loadQuote(c.Context(), s.db, i64(r["id"]))
		if err != nil {
			return err
		}
		out = append(out, q)
	}
	return c.OK(out)
}

func (s *Server) getQuote(c *Ctx) error {
	id, err := c.PathID("id")
	if err != nil {
		return err
	}
	q, err := s.loadQuote(c.Context(), s.db, id)
	if err != nil {
		return err
	}
	return c.OK(q)
}

type quoteItemReq struct {
	ServiceID   *int64  `json:"service_id"`
	PartID      *int64  `json:"part_id"`
	ItemType    string  `json:"item_type"`
	Description string  `json:"description"`
	Qty         float64 `json:"qty"`
	UnitPrice   float64 `json:"unit_price"`
	PartCost    float64 `json:"part_cost"`
	DiscountPct float64 `json:"discount_pct"`
}

func (s *Server) checkDiscount(c *Ctx, pct float64) error {
	maxPct := s.settings.Float(c.User.TenantID, "descuento_max_sin_admin", 10)
	if domain.DiscountNeedsAuthorization(pct, maxPct, c.User.Role) {
		return forbidden(fmt.Sprintf("Un descuento mayor al %.0f%% requiere autorización de administrador", maxPct))
	}
	return nil
}

func (s *Server) createQuote(c *Ctx) error {
	orderID, err := c.PathID("id")
	if err != nil {
		return err
	}
	var req struct {
		Title       string         `json:"title"`
		DiscountPct float64        `json:"discount_pct"`
		Notes       string         `json:"notes"`
		Items       []quoteItemReq `json:"items"`
	}
	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := s.checkDiscount(c, req.DiscountPct); err != nil {
		return err
	}
	if strings.TrimSpace(req.Title) == "" {
		req.Title = fmt.Sprintf("Presupuesto Orden #%d", orderID)
	}
	var qid int64
	err = s.inTx(c.Context(), func(q db.Querier) error {
		row, err := db.Row(c.Context(), q, `
			INSERT INTO quotes (order_id, title, discount_pct, notes, created_by)
			VALUES ($1,$2,$3,$4,$5) RETURNING id`,
			orderID, strings.TrimSpace(req.Title), req.DiscountPct, emptyToNil(req.Notes), c.User.UserID)
		if err != nil {
			return err
		}
		qid = i64(row["id"])
		for _, it := range req.Items {
			if err := s.insertQuoteItem(c, q, qid, it); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	out, err := s.loadQuote(c.Context(), s.db, qid)
	if err != nil {
		return err
	}
	return c.Created(out)
}

func (s *Server) insertQuoteItem(c *Ctx, q db.Querier, quoteID int64, it quoteItemReq) error {
	if err := s.checkDiscount(c, it.DiscountPct); err != nil {
		return err
	}
	if it.Qty <= 0 {
		it.Qty = 1
	}
	if it.ItemType == "" {
		if it.PartID != nil {
			it.ItemType = "repuesto"
		} else {
			it.ItemType = "mano_obra"
		}
	}
	desc := strings.TrimSpace(it.Description)
	if it.ServiceID != nil && desc == "" {
		sc, err := db.Row(c.Context(), q, `SELECT name, labor_price, parts_est_cost FROM service_catalog WHERE id = $1`, *it.ServiceID)
		if err == nil {
			desc = str(sc["name"])
			if it.UnitPrice == 0 {
				it.UnitPrice = num(sc["labor_price"])
			}
			if it.PartCost == 0 {
				it.PartCost = num(sc["parts_est_cost"])
			}
		}
	}
	if it.PartID != nil && desc == "" {
		pt, err := db.Row(c.Context(), q, `SELECT name, sale_price, cost_price FROM parts WHERE id = $1`, *it.PartID)
		if err == nil {
			desc = str(pt["name"])
			if it.UnitPrice == 0 {
				it.UnitPrice = num(pt["sale_price"])
			}
			if it.PartCost == 0 {
				it.PartCost = num(pt["cost_price"])
			}
		}
	}
	if desc == "" {
		return badRequest("Cada ítem del presupuesto debe tener descripción")
	}
	_, err := q.Exec(c.Context(), `
		INSERT INTO quote_items (quote_id, service_id, part_id, item_type, description, qty, unit_price, part_cost, discount_pct)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		quoteID, it.ServiceID, it.PartID, it.ItemType, desc, it.Qty, it.UnitPrice, it.PartCost, it.DiscountPct)
	return err
}

func (s *Server) updateQuote(c *Ctx) error {
	id, err := c.PathID("id")
	if err != nil {
		return err
	}
	var req struct {
		Title       string  `json:"title"`
		DiscountPct float64 `json:"discount_pct"`
		Notes       string  `json:"notes"`
	}
	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := s.checkDiscount(c, req.DiscountPct); err != nil {
		return err
	}
	if _, err := s.db.Exec(c.Context(), `
		UPDATE quotes SET title = COALESCE(NULLIF($2,''), title), discount_pct=$3, notes=$4, updated_at=now() WHERE id=$1`,
		id, strings.TrimSpace(req.Title), req.DiscountPct, emptyToNil(req.Notes)); err != nil {
		return err
	}
	return s.getQuote(c)
}

func (s *Server) addQuoteItem(c *Ctx) error {
	id, err := c.PathID("id")
	if err != nil {
		return err
	}
	var req quoteItemReq
	if err := c.Bind(&req); err != nil {
		return err
	}
	if err := s.insertQuoteItem(c, s.db, id, req); err != nil {
		return err
	}
	return s.getQuote(c)
}

func (s *Server) deleteQuoteItem(c *Ctx) error {
	id, err := c.PathID("id")
	if err != nil {
		return err
	}
	res, err := s.db.Exec(c.Context(), `DELETE FROM quote_items WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if res.RowsAffected() == 0 {
		return notFound("Ítem no encontrado")
	}
	return c.OK(map[string]any{"ok": true})
}

func (s *Server) sendQuote(c *Ctx) error {
	id, err := c.PathID("id")
	if err != nil {
		return err
	}
	err = s.inTx(c.Context(), func(q db.Querier) error {
		quote, err := db.Row(c.Context(), q, `SELECT order_id FROM quotes WHERE id = $1`, id)
		if err != nil {
			return err
		}
		if _, err := q.Exec(c.Context(), `UPDATE quotes SET status = 'enviado', updated_at = now() WHERE id = $1 AND status = 'borrador'`, id); err != nil {
			return err
		}
		orderID := i64(quote["order_id"])
		ord, err := db.Row(c.Context(), q, `SELECT status FROM service_orders WHERE id = $1 FOR UPDATE`, orderID)
		if err == nil && domain.CanTransition(str(ord["status"]), domain.StatusPresupuestoEnviado) {
			_, _ = q.Exec(c.Context(), `UPDATE service_orders SET status = $2, updated_at = now() WHERE id = $1`, orderID, domain.StatusPresupuestoEnviado)
			_, _ = q.Exec(c.Context(), `INSERT INTO order_status_log (order_id, from_status, to_status, note, changed_by) VALUES ($1,$2,$3,'Cotización enviada al cliente',$4)`,
				orderID, ord["status"], domain.StatusPresupuestoEnviado, c.User.UserID)
		}
		return nil
	})
	if err != nil {
		return err
	}
	return s.getQuote(c)
}

func (s *Server) sendQuoteOTP(c *Ctx) error {
	id, err := c.PathID("id")
	if err != nil {
		return err
	}
	code := security.RandomDigits(6)
	exp := time.Now().Add(15 * time.Minute)
	if _, err := s.db.Exec(c.Context(), `UPDATE quotes SET otp_code=$2, otp_expires_at=$3 WHERE id=$1`, id, code, exp); err != nil {
		return err
	}
	q, err := db.Row(c.Context(), s.db, `
		SELECT q.title, o.order_number, o.customer_id FROM quotes q JOIN service_orders o ON o.id = q.order_id WHERE q.id = $1`, id)
	if err == nil {
		if cust, err2 := db.Row(c.Context(), s.db, `SELECT * FROM customers WHERE id = $1`, q["customer_id"]); err2 == nil {
			msg := fmt.Sprintf("Código %s para aprobar el presupuesto de la orden %s (válido 15 min).", code, str(q["order_number"]))
			s.notifyCustomer(c.Context(), cust, nil, "otp_presupuesto", "Aprobación de presupuesto", msg)
		}
	}
	return c.OK(map[string]any{"ok": true, "expires_at": exp, "demo_otp": code})
}

func (s *Server) approveQuote(c *Ctx) error {
	id, err := c.PathID("id")
	if err != nil {
		return err
	}
	var req struct {
		ApprovedIDs  []int64 `json:"approved_item_ids"`
		RejectedIDs  []int64 `json:"rejected_item_ids"`
		SignedByName string  `json:"signed_by_name"`
		Method       string  `json:"method"`
		OTPCode      string  `json:"otp_code"`
	}
	if err := c.Bind(&req); err != nil {
		return err
	}
	if req.Method == "" {
		req.Method = "presencial"
	}

	err = s.inTx(c.Context(), func(q db.Querier) error {
		quote, err := db.Row(c.Context(), q, `SELECT * FROM quotes WHERE id = $1 FOR UPDATE`, id)
		if err != nil {
			return err
		}
		if req.Method == "otp" {
			exp, ok := quote["otp_expires_at"].(time.Time)
			if str(quote["otp_code"]) == "" || !ok || time.Now().After(exp) || str(quote["otp_code"]) != strings.TrimSpace(req.OTPCode) {
				return badRequest("Código OTP inválido o expirado")
			}
		}
		if len(req.ApprovedIDs) == 0 && len(req.RejectedIDs) == 0 {
			_, _ = q.Exec(c.Context(), `UPDATE quote_items SET status = 'aprobado' WHERE quote_id = $1 AND status = 'propuesto'`, id)
		} else {
			for _, itemID := range req.ApprovedIDs {
				_, _ = q.Exec(c.Context(), `UPDATE quote_items SET status = 'aprobado' WHERE id = $1 AND quote_id = $2`, itemID, id)
			}
			for _, itemID := range req.RejectedIDs {
				_, _ = q.Exec(c.Context(), `UPDATE quote_items SET status = 'rechazado' WHERE id = $1 AND quote_id = $2`, itemID, id)
			}
		}
		items, err := db.Rows(c.Context(), q, `SELECT status FROM quote_items WHERE quote_id = $1`, id)
		if err != nil {
			return err
		}
		appCnt, rejCnt := 0, 0
		for _, it := range items {
			switch str(it["status"]) {
			case "aprobado", "en_proceso", "completado":
				appCnt++
			case "rechazado":
				rejCnt++
			}
		}
		qStatus := "parcial"
		if appCnt == 0 && rejCnt > 0 {
			qStatus = "rechazado"
		} else if appCnt == len(items) && appCnt > 0 {
			qStatus = "aprobado"
		}
		if _, err := q.Exec(c.Context(), `
			UPDATE quotes SET status=$2, approval_method=$3, signed_by_name=$4, approved_at=now(), updated_at=now() WHERE id=$1`,
			id, qStatus, req.Method, emptyToNil(req.SignedByName)); err != nil {
			return err
		}
		orderID := i64(quote["order_id"])
		if appCnt > 0 {
			ord, err := db.Row(c.Context(), q, `SELECT status FROM service_orders WHERE id = $1 FOR UPDATE`, orderID)
			if err == nil && domain.CanTransition(str(ord["status"]), domain.StatusAprobado) {
				_, _ = q.Exec(c.Context(), `UPDATE service_orders SET status = 'aprobado', updated_at = now() WHERE id = $1`, orderID)
				_, _ = q.Exec(c.Context(), `INSERT INTO order_status_log (order_id, from_status, to_status, note, changed_by) VALUES ($1,$2,'aprobado','Presupuesto aprobado por el cliente',$3)`,
					orderID, ord["status"], c.User.UserID)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	return s.getQuote(c)
}

// completeQuoteItem marca un ítem como completado y descuenta automáticamente repuestos del Kardex (RF-14).
func (s *Server) completeQuoteItem(c *Ctx) error {
	itemID, err := c.PathID("id")
	if err != nil {
		return err
	}
	var consumed []map[string]any
	err = s.inTx(c.Context(), func(q db.Querier) error {
		it, err := db.Row(c.Context(), q, `
			SELECT qi.*, q.order_id, b.branch_id
			  FROM quote_items qi
			  JOIN quotes q ON q.id = qi.quote_id
			  JOIN service_orders o ON o.id = q.order_id
			  JOIN bays b ON b.id = o.bay_id
			 WHERE qi.id = $1 FOR UPDATE OF qi`, itemID)
		if err != nil {
			return err
		}
		if str(it["status"]) == "completado" {
			return conflict("Este ítem ya fue marcado como completado")
		}
		if str(it["status"]) == "rechazado" {
			return badRequest("No se puede completar un ítem rechazado")
		}
		orderID := i64(it["order_id"])
		branchID := i64(it["branch_id"])
		if it["part_id"] != nil {
			partID := i64(it["part_id"])
			qty := num(it["qty"])
			after, err := adjustBranchStock(c.Context(), q, partID, branchID, -qty)
			if err != nil {
				return err
			}
			_, err = q.Exec(c.Context(), `
				INSERT INTO stock_movements (part_id, branch_id, order_id, quote_item_id, movement_type, qty, stock_after, notes, created_by)
				VALUES ($1,$2,$3,$4,'salida',$5,$6,'Consumo directo en orden de servicio',$7)`,
				partID, branchID, orderID, itemID, -qty, after, c.User.UserID)
			if err != nil {
				return err
			}
			consumed = append(consumed, map[string]any{"part_id": partID, "qty": qty, "stock_after": after})
		}
		if it["service_id"] != nil {
			kit, err := db.Rows(c.Context(), q, `SELECT part_id, qty FROM service_part_kits WHERE service_id = $1`, i64(it["service_id"]))
			if err != nil {
				return err
			}
			for _, k := range kit {
				partID := i64(k["part_id"])
				qty := num(k["qty"]) * num(it["qty"])
				after, err := adjustBranchStock(c.Context(), q, partID, branchID, -qty)
				if err != nil {
					return err
				}
				_, err = q.Exec(c.Context(), `
					INSERT INTO stock_movements (part_id, branch_id, order_id, quote_item_id, movement_type, qty, stock_after, notes, created_by)
					VALUES ($1,$2,$3,$4,'salida',$5,$6,'Consumo automático por kit de servicio',$7)`,
					partID, branchID, orderID, itemID, -qty, after, c.User.UserID)
				if err != nil {
					return err
				}
				consumed = append(consumed, map[string]any{"part_id": partID, "qty": qty, "stock_after": after})
			}
		}
		_, err = q.Exec(c.Context(), `UPDATE quote_items SET status = 'completado', completed_by = $2, completed_at = now() WHERE id = $1`, itemID, c.User.UserID)
		return err
	})
	if err != nil {
		return err
	}
	return c.OK(map[string]any{"ok": true, "consumed_parts": consumed})
}

func (s *Server) billableItems(c *Ctx) error {
	orderID, err := c.PathID("id")
	if err != nil {
		return err
	}
	rows, err := db.Rows(c.Context(), s.db, `
		SELECT qi.*
		  FROM quote_items qi
		  JOIN quotes q ON q.id = qi.quote_id
		 WHERE q.order_id = $1 AND qi.status IN ('aprobado','completado')
		   AND NOT EXISTS (SELECT 1 FROM invoice_items ii JOIN invoices inv ON inv.id = ii.invoice_id
		                    WHERE ii.quote_item_id = qi.id AND inv.status <> 'anulada')
		 ORDER BY qi.id`, orderID)
	if err != nil {
		return err
	}
	return c.OK(rows)
}

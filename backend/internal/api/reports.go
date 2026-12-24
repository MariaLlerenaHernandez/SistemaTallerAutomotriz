package api

import (
	"time"

	"sigo-taller/internal/db"
)

func (c *Ctx) rangeOrMonth() (string, string) {
	now := time.Now().In(c.s.cfg.Location)
	from := c.Query("from")
	to := c.Query("to")
	if from == "" {
		from = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location()).Format("2006-01-02")
	}
	if to == "" {
		to = now.Format("2006-01-02")
	}
	return from, to
}

func (s *Server) dashboard(c *Ctx) error {
	return s.serveCached(c, cacheKey(c.Context(), "dash", "home"), 20*time.Second, func() (any, error) {
		byStatus, err := db.Rows(c.Context(), s.db, `
		SELECT status, COUNT(*) AS total FROM service_orders GROUP BY status ORDER BY total DESC`)
		if err != nil {
			return nil, err
		}
		lowStock, err := db.Rows(c.Context(), s.db, `
		SELECT p.id, p.sku, p.name, p.min_stock, COALESCE(SUM(bs.quantity),0) AS current_stock
		  FROM parts p LEFT JOIN branch_stock bs ON bs.part_id = p.id
		 WHERE p.active GROUP BY p.id HAVING COALESCE(SUM(bs.quantity),0) <= p.min_stock`)
		if err != nil {
			return nil, err
		}
		totals, err := db.Row(c.Context(), s.db, `
		SELECT (SELECT COUNT(*) FROM customers WHERE active) AS customers,
		       (SELECT COUNT(*) FROM vehicles WHERE active) AS vehicles,
		       (SELECT COUNT(*) FROM service_orders WHERE status NOT IN ('entregado','cancelado')) AS active_orders,
		       (SELECT COALESCE(SUM(total),0) FROM invoices WHERE status <> 'anulada' AND issued_at >= date_trunc('month', now())) AS month_revenue`)
		if err != nil {
			return nil, err
		}
		return map[string]any{
			"totals":           totals,
			"orders_by_status": byStatus,
			"low_stock_parts":  lowStock,
		}, nil
	})
}

func (s *Server) revenueReport(c *Ctx) error {
	from, to := c.rangeOrMonth()
	rows, err := db.Rows(c.Context(), s.db, `
		SELECT date_trunc('day', issued_at)::date AS day, COUNT(*) AS invoices,
		       COALESCE(SUM(total),0) AS billed, COALESCE(SUM(paid_total),0) AS collected
		  FROM invoices
		 WHERE status <> 'anulada' AND issued_at >= $1::date AND issued_at < ($2::date + interval '1 day')
		 GROUP BY 1 ORDER BY 1`, from, to)
	if err != nil {
		return err
	}
	return c.OK(map[string]any{"from": from, "to": to, "days": rows})
}

func (s *Server) ordersReport(c *Ctx) error {
	from, to := c.rangeOrMonth()
	rows, err := db.Rows(c.Context(), s.db, `
		SELECT u.full_name AS mechanic_name, o.status, COUNT(*) AS count
		  FROM service_orders o JOIN users u ON u.id = o.mechanic_id
		 WHERE o.created_at >= $1::date AND o.created_at < ($2::date + interval '1 day')
		 GROUP BY 1, 2 ORDER BY 1, 2`, from, to)
	if err != nil {
		return err
	}
	return c.OK(map[string]any{"from": from, "to": to, "summary": rows})
}

func (s *Server) inventoryReport(c *Ctx) error {
	rows, err := db.Rows(c.Context(), s.db, `
		SELECT p.sku, p.name, p.category, p.cost_price, p.sale_price, p.min_stock,
		       COALESCE(SUM(bs.quantity),0) AS total_stock,
		       COALESCE(SUM(bs.quantity),0) * p.cost_price AS stock_value
		  FROM parts p LEFT JOIN branch_stock bs ON bs.part_id = p.id
		 WHERE p.active GROUP BY p.id ORDER BY stock_value DESC`)
	if err != nil {
		return err
	}
	return c.OK(rows)
}

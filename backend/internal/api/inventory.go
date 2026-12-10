package api

import (
	"context"
	"strings"

	"sigo-taller/internal/db"
)

func (s *Server) listParts(c *Ctx) error {
	branchID := c.QueryInt("branch_id", 0)
	rows, err := db.Rows(c.Context(), s.db, `
		SELECT p.*,
		       COALESCE(SUM(bs.quantity), 0) AS total_stock,
		       COALESCE((SELECT SUM(quantity) FROM branch_stock b2 WHERE b2.part_id = p.id AND b2.branch_id = $1), 0) AS branch_stock
		  FROM parts p
		  LEFT JOIN branch_stock bs ON bs.part_id = p.id
		 WHERE p.active
		 GROUP BY p.id
		 ORDER BY p.category, p.name`, branchID)
	if err != nil {
		return err
	}
	return c.OK(rows)
}

type partReq struct {
	SKU          string  `json:"sku"`
	Name         string  `json:"name"`
	Category     string  `json:"category"`
	Brand        string  `json:"brand"`
	Unit         string  `json:"unit"`
	CostPrice    float64 `json:"cost_price"`
	SalePrice    float64 `json:"sale_price"`
	MinStock     float64 `json:"min_stock"`
	BranchID     int64   `json:"branch_id"`
	InitialStock float64 `json:"initial_stock"`
}

func (s *Server) createPart(c *Ctx) error {
	var req partReq
	if err := c.Bind(&req); err != nil {
		return err
	}
	if strings.TrimSpace(req.SKU) == "" || strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.Category) == "" {
		return badRequest("SKU, nombre y categoría son obligatorios")
	}
	if req.Unit == "" {
		req.Unit = "unidad"
	}
	if req.BranchID <= 0 {
		req.BranchID = 1
	}
	var out map[string]any
	err := s.inTx(c.Context(), func(q db.Querier) error {
		row, err := db.Row(c.Context(), q, `
			INSERT INTO parts (sku, name, category, brand, unit, cost_price, sale_price, min_stock)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING *`,
			strings.ToUpper(strings.TrimSpace(req.SKU)), strings.TrimSpace(req.Name), req.Category,
			emptyToNil(req.Brand), req.Unit, req.CostPrice, req.SalePrice, req.MinStock)
		if err != nil {
			return err
		}
		if req.InitialStock > 0 {
			after, err := adjustBranchStock(c.Context(), q, i64(row["id"]), req.BranchID, req.InitialStock)
			if err != nil {
				return err
			}
			_, err = q.Exec(c.Context(), `
				INSERT INTO stock_movements (part_id, branch_id, movement_type, qty, stock_after, notes, created_by)
				VALUES ($1,$2,'entrada',$3,$4,'Stock inicial',$5)`,
				row["id"], req.BranchID, req.InitialStock, after, c.User.UserID)
			if err != nil {
				return err
			}
		}
		out = row
		return nil
	})
	if err != nil {
		return err
	}
	return c.Created(out)
}

func (s *Server) updatePart(c *Ctx) error {
	id, err := c.PathID("id")
	if err != nil {
		return err
	}
	var req partReq
	if err := c.Bind(&req); err != nil {
		return err
	}
	row, err := db.Row(c.Context(), s.db, `
		UPDATE parts SET name=$2, category=$3, brand=$4, unit=$5, cost_price=$6, sale_price=$7, min_stock=$8
		 WHERE id=$1 RETURNING *`,
		id, strings.TrimSpace(req.Name), req.Category, emptyToNil(req.Brand), req.Unit, req.CostPrice, req.SalePrice, req.MinStock)
	if err != nil {
		return err
	}
	return c.OK(row)
}

func adjustBranchStock(ctx context.Context, q db.Querier, partID, branchID any, delta float64) (float64, error) {
	if _, err := q.Exec(ctx, `INSERT INTO branch_stock (part_id, branch_id, quantity) VALUES ($1,$2,0) ON CONFLICT DO NOTHING`, partID, branchID); err != nil {
		return 0, err
	}
	row, err := db.Row(ctx, q, `SELECT quantity FROM branch_stock WHERE part_id = $1 AND branch_id = $2 FOR UPDATE`, partID, branchID)
	if err != nil {
		return 0, err
	}
	cur := num(row["quantity"])
	next := cur + delta
	if next < 0 {
		return cur, conflict("Stock insuficiente en la sucursal para realizar el movimiento")
	}
	_, err = q.Exec(ctx, `UPDATE branch_stock SET quantity = $3 WHERE part_id = $1 AND branch_id = $2`, partID, branchID, next)
	return next, err
}

func (s *Server) createStockMovement(c *Ctx) error {
	partID, err := c.PathID("id")
	if err != nil {
		return err
	}
	var req struct {
		BranchID     int64   `json:"branch_id"`
		ToBranchID   int64   `json:"to_branch_id"`
		OrderID      *int64  `json:"order_id"`
		MovementType string  `json:"movement_type"`
		Qty          float64 `json:"qty"`
		Notes        string  `json:"notes"`
	}
	if err := c.Bind(&req); err != nil {
		return err
	}
	if req.BranchID <= 0 {
		req.BranchID = 1
	}
	if req.Qty <= 0 {
		return badRequest("La cantidad debe ser mayor a cero")
	}
	var mov map[string]any
	err = s.inTx(c.Context(), func(q db.Querier) error {
		switch req.MovementType {
		case "entrada", "devolucion":
			after, err := adjustBranchStock(c.Context(), q, partID, req.BranchID, req.Qty)
			if err != nil {
				return err
			}
			mov, err = db.Row(c.Context(), q, `
				INSERT INTO stock_movements (part_id, branch_id, order_id, movement_type, qty, stock_after, notes, created_by)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING *`,
				partID, req.BranchID, req.OrderID, req.MovementType, req.Qty, after, emptyToNil(req.Notes), c.User.UserID)
			return err
		case "salida":
			after, err := adjustBranchStock(c.Context(), q, partID, req.BranchID, -req.Qty)
			if err != nil {
				return err
			}
			mov, err = db.Row(c.Context(), q, `
				INSERT INTO stock_movements (part_id, branch_id, order_id, movement_type, qty, stock_after, notes, created_by)
				VALUES ($1,$2,$3,'salida',$4,$5,$6,$7) RETURNING *`,
				partID, req.BranchID, req.OrderID, -req.Qty, after, emptyToNil(req.Notes), c.User.UserID)
			return err
		case "traslado":
			if req.ToBranchID <= 0 || req.ToBranchID == req.BranchID {
				return badRequest("Debe indicar una sucursal destino diferente")
			}
			afterOut, err := adjustBranchStock(c.Context(), q, partID, req.BranchID, -req.Qty)
			if err != nil {
				return err
			}
			mov, err = db.Row(c.Context(), q, `
				INSERT INTO stock_movements (part_id, branch_id, movement_type, qty, stock_after, notes, created_by)
				VALUES ($1,$2,'traslado_out',$3,$4,$5,$6) RETURNING *`,
				partID, req.BranchID, -req.Qty, afterOut, emptyToNil(req.Notes), c.User.UserID)
			if err != nil {
				return err
			}
			afterIn, err := adjustBranchStock(c.Context(), q, partID, req.ToBranchID, req.Qty)
			if err != nil {
				return err
			}
			_, err = q.Exec(c.Context(), `
				INSERT INTO stock_movements (part_id, branch_id, movement_type, qty, stock_after, notes, created_by)
				VALUES ($1,$2,'traslado_in',$3,$4,$5,$6)`,
				partID, req.ToBranchID, req.Qty, afterIn, emptyToNil(req.Notes), c.User.UserID)
			return err
		default:
			return badRequest("Tipo de movimiento inválido (use entrada, salida, devolucion o traslado)")
		}
	})
	if err != nil {
		return err
	}
	return c.Created(mov)
}

func (s *Server) listStockMovements(c *Ctx) error {
	partID := c.QueryInt("part_id", 0)
	rows, err := db.Rows(c.Context(), s.db, `
		SELECT sm.*, p.sku, p.name AS part_name, br.name AS branch_name, u.full_name AS created_by_name
		  FROM stock_movements sm
		  JOIN parts p ON p.id = sm.part_id
		  JOIN branches br ON br.id = sm.branch_id
		  LEFT JOIN users u ON u.id = sm.created_by
		 WHERE ($1 = 0 OR sm.part_id = $1)
		 ORDER BY sm.id DESC LIMIT $2`, partID, c.QueryInt("limit", 200))
	if err != nil {
		return err
	}
	return c.OK(rows)
}

func (s *Server) getServiceKit(c *Ctx) error {
	serviceID, err := c.PathID("id")
	if err != nil {
		return err
	}
	rows, err := db.Rows(c.Context(), s.db, `
		SELECT k.*, p.sku, p.name AS part_name, p.unit
		  FROM service_part_kits k JOIN parts p ON p.id = k.part_id
		 WHERE k.service_id = $1 ORDER BY p.name`, serviceID)
	if err != nil {
		return err
	}
	return c.OK(rows)
}

func (s *Server) saveServiceKit(c *Ctx) error {
	serviceID, err := c.PathID("id")
	if err != nil {
		return err
	}
	var items []struct {
		PartID int64   `json:"part_id"`
		Qty    float64 `json:"qty"`
	}
	if err := c.Bind(&items); err != nil {
		return err
	}
	err = s.inTx(c.Context(), func(q db.Querier) error {
		if _, err := q.Exec(c.Context(), `DELETE FROM service_part_kits WHERE service_id = $1`, serviceID); err != nil {
			return err
		}
		for _, it := range items {
			if it.PartID <= 0 || it.Qty <= 0 {
				continue
			}
			if _, err := q.Exec(c.Context(), `INSERT INTO service_part_kits (service_id, part_id, qty) VALUES ($1,$2,$3)`,
				serviceID, it.PartID, it.Qty); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	return s.getServiceKit(c)
}

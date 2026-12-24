package api

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"sigo-taller/internal/bus"
	"sigo-taller/internal/db"
	"sigo-taller/internal/domain"
	"sigo-taller/internal/security"
)

const orderSelect = `
	SELECT o.*, v.plate, v.brand, v.model, v.year, v.brake_alert, v.oil_leak_alert, v.engine_light_alert, v.warranty_active,
	       c.full_name AS customer_name, c.phone AS customer_phone, c.email AS customer_email,
	       u.full_name AS mechanic_name, u.color AS mechanic_color,
	       b.name AS bay_name, b.branch_id, br.name AS branch_name
	  FROM service_orders o
	  JOIN vehicles v ON v.id = o.vehicle_id
	  JOIN customers c ON c.id = o.customer_id
	  JOIN users u ON u.id = o.mechanic_id
	  JOIN bays b ON b.id = o.bay_id
	  JOIN branches br ON br.id = b.branch_id`

func (s *Server) listOrders(c *Ctx) error {
	status := c.Query("status")
	mechID := c.QueryInt("mechanic_id", 0)
	branchID := c.QueryInt("branch_id", 0)
	rows, err := db.Rows(c.Context(), s.db, orderSelect+`
		 WHERE ($1 = '' OR o.status = $1)
		   AND ($2 = 0 OR o.mechanic_id = $2)
		   AND ($3 = 0 OR b.branch_id = $3)
		 ORDER BY o.id DESC LIMIT $4`, status, mechID, branchID, c.QueryInt("limit", 100))
	if err != nil {
		return err
	}
	for _, r := range rows {
		r["next_statuses"] = domain.AllowedNextStatuses(str(r["status"]))
	}
	return c.OK(rows)
}

func (s *Server) getOrder(c *Ctx) error {
	id, err := c.PathID("id")
	if err != nil {
		return err
	}
	row, err := db.Row(c.Context(), s.db, orderSelect+` WHERE o.id = $1`, id)
	if err != nil {
		return err
	}
	row["next_statuses"] = domain.AllowedNextStatuses(str(row["status"]))
	row["vehicle_alerts"] = domain.VehicleAlerts(row)
	logRows, err := db.Rows(c.Context(), s.db, `
		SELECT l.*, u.full_name AS changed_by_name
		  FROM order_status_log l LEFT JOIN users u ON u.id = l.changed_by
		 WHERE l.order_id = $1 ORDER BY l.id`, id)
	if err != nil {
		return err
	}
	row["status_log"] = logRows
	c.Audit(id, i64(row["vehicle_id"]), nil)
	return c.OK(row)
}

type orderReq struct {
	VehicleID      int64          `json:"vehicle_id"`
	MechanicID     int64          `json:"mechanic_id"`
	BayID          int64          `json:"bay_id"`
	ScheduledStart time.Time      `json:"scheduled_start"`
	ScheduledEnd   time.Time      `json:"scheduled_end"`
	Priority       string         `json:"priority"`
	EntryMileage   int            `json:"entry_mileage"`
	FuelLevel      string         `json:"fuel_level"`
	EntryReason    string         `json:"entry_reason"`
	EntryChecklist map[string]any `json:"entry_checklist"`
	Notes          string         `json:"notes"`
	WarrantyDays   int            `json:"warranty_days"`
}

func (s *Server) createOrder(c *Ctx) error {
	var req orderReq
	if err := c.Bind(&req); err != nil {
		return err
	}
	if req.VehicleID <= 0 || req.MechanicID <= 0 || req.BayID <= 0 || strings.TrimSpace(req.EntryReason) == "" {
		return badRequest("Vehículo, mecánico, bahía y motivo de ingreso son obligatorios")
	}
	if req.ScheduledStart.IsZero() {
		req.ScheduledStart = time.Now()
	}
	if req.ScheduledEnd.IsZero() || !req.ScheduledEnd.After(req.ScheduledStart) {
		req.ScheduledEnd = req.ScheduledStart.Add(2 * time.Hour)
	}
	if req.Priority == "" {
		req.Priority = "normal"
	}
	if req.FuelLevel == "" {
		req.FuelLevel = "1/2"
	}
	if req.WarrantyDays <= 0 {
		req.WarrantyDays = 30
	}
	chkJSON, _ := json.Marshal(req.EntryChecklist)
	if req.EntryChecklist == nil {
		chkJSON = []byte("{}")
	}

	var id int64
	err := s.inTx(c.Context(), func(q db.Querier) error {
		v, err := db.Row(c.Context(), q, `SELECT customer_id, current_mileage FROM vehicles WHERE id = $1`, req.VehicleID)
		if err != nil {
			return err
		}
		mileage := req.EntryMileage
		if mileage <= 0 {
			mileage = int(i64(v["current_mileage"]))
		} else if int64(mileage) > i64(v["current_mileage"]) {
			_, _ = q.Exec(c.Context(), `UPDATE vehicles SET current_mileage = $2, updated_at = now() WHERE id = $1`, req.VehicleID, mileage)
		}
		row, err := db.Row(c.Context(), q, `
			INSERT INTO service_orders (vehicle_id, customer_id, mechanic_id, bay_id, scheduled_start, scheduled_end,
			                            priority, entry_mileage, fuel_level, entry_reason, entry_checklist, notes, warranty_days, created_by)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14) RETURNING id`,
			req.VehicleID, v["customer_id"], req.MechanicID, req.BayID, req.ScheduledStart, req.ScheduledEnd,
			req.Priority, mileage, req.FuelLevel, strings.TrimSpace(req.EntryReason), string(chkJSON), emptyToNil(req.Notes), req.WarrantyDays, c.User.UserID)
		if err != nil {
			return err
		}
		id = i64(row["id"])
		_, err = q.Exec(c.Context(), `
			INSERT INTO order_status_log (order_id, from_status, to_status, note, changed_by)
			VALUES ($1, NULL, 'ingresado', 'Vehículo recibido en taller', $2)`, id, c.User.UserID)
		return err
	})
	if err != nil {
		return err
	}
	_ = s.notifyOrder(c.Context(), id, "ingreso")
	row, err := db.Row(c.Context(), s.db, orderSelect+` WHERE o.id = $1`, id)
	if err != nil {
		return err
	}
	row["next_statuses"] = domain.AllowedNextStatuses(str(row["status"]))
	c.Audit(id, req.VehicleID, map[string]any{"status": "ingresado"})
	return c.Created(row)
}

func (s *Server) updateOrder(c *Ctx) error {
	id, err := c.PathID("id")
	if err != nil {
		return err
	}
	var req orderReq
	if err := c.Bind(&req); err != nil {
		return err
	}
	if !req.ScheduledEnd.After(req.ScheduledStart) {
		return badRequest("La hora de fin debe ser posterior a la hora de inicio")
	}
	_, err = s.db.Exec(c.Context(), `
		UPDATE service_orders SET mechanic_id=$2, bay_id=$3, scheduled_start=$4, scheduled_end=$5,
		       priority=$6, notes=$7, updated_at=now()
		 WHERE id=$1`,
		id, req.MechanicID, req.BayID, req.ScheduledStart, req.ScheduledEnd, req.Priority, emptyToNil(req.Notes))
	if err != nil {
		return err
	}
	row, err := db.Row(c.Context(), s.db, orderSelect+` WHERE o.id = $1`, id)
	if err != nil {
		return err
	}
	return c.OK(row)
}

// changeOrderStatus aplica la máquina de transiciones de estado del taller.
func (s *Server) changeOrderStatus(c *Ctx) error {
	id, err := c.PathID("id")
	if err != nil {
		return err
	}
	var req struct {
		Status      string `json:"status"`
		Note        string `json:"note"`
		ExitMileage int    `json:"exit_mileage"`
	}
	if err := c.Bind(&req); err != nil {
		return err
	}
	if !domain.IsValidOrderStatus(req.Status) {
		return badRequest("Estado de orden inválido")
	}

	var from string
	var vehicleID int64
	err = s.inTx(c.Context(), func(q db.Querier) error {
		cur, err := db.Row(c.Context(), q, `SELECT id, status, vehicle_id, entry_mileage FROM service_orders WHERE id = $1 FOR UPDATE`, id)
		if err != nil {
			return err
		}
		from = str(cur["status"])
		vehicleID = i64(cur["vehicle_id"])
		if !domain.CanTransition(from, req.Status) {
			return conflict(fmt.Sprintf("Transición no permitida de '%s' a '%s'", from, req.Status))
		}
		if req.Status == domain.StatusEntregado {
			exitMileage := req.ExitMileage
			if exitMileage <= 0 {
				exitMileage = int(i64(cur["entry_mileage"]))
			}
			if _, err := q.Exec(c.Context(), `
				UPDATE service_orders SET status=$2, exit_mileage=$3, delivered_at=now(), updated_at=now() WHERE id=$1`,
				id, req.Status, exitMileage); err != nil {
				return err
			}
			_, _ = q.Exec(c.Context(), `UPDATE vehicles SET current_mileage = GREATEST(current_mileage, $2), updated_at = now() WHERE id = $1`, vehicleID, exitMileage)
		} else if req.Status == domain.StatusCancelado {
			if _, err := q.Exec(c.Context(), `
				UPDATE service_orders SET status=$2, cancel_reason=$3, updated_at=now() WHERE id=$1`,
				id, req.Status, emptyToNil(req.Note)); err != nil {
				return err
			}
		} else {
			if _, err := q.Exec(c.Context(), `UPDATE service_orders SET status=$2, updated_at=now() WHERE id=$1`, id, req.Status); err != nil {
				return err
			}
		}
		_, err = q.Exec(c.Context(), `
			INSERT INTO order_status_log (order_id, from_status, to_status, note, changed_by)
			VALUES ($1,$2,$3,$4,$5)`, id, from, req.Status, emptyToNil(req.Note), c.User.UserID)
		return err
	})
	if err != nil {
		return err
	}
	if req.Status == domain.StatusListoEntrega || req.Status == domain.StatusCancelado || req.Status == domain.StatusEntregado {
		_ = s.notifyOrder(c.Context(), id, req.Status)
	}
	row, err := db.Row(c.Context(), s.db, orderSelect+` WHERE o.id = $1`, id)
	if err != nil {
		return err
	}
	row["next_statuses"] = domain.AllowedNextStatuses(str(row["status"]))
	c.Audit(id, vehicleID, map[string]any{"from": from, "to": req.Status})
	return c.OK(row)
}

func (s *Server) orderLog(c *Ctx) error {
	id, err := c.PathID("id")
	if err != nil {
		return err
	}
	rows, err := db.Rows(c.Context(), s.db, `
		SELECT l.*, u.full_name AS changed_by_name
		  FROM order_status_log l LEFT JOIN users u ON u.id = l.changed_by
		 WHERE l.order_id = $1 ORDER BY l.id`, id)
	if err != nil {
		return err
	}
	return c.OK(rows)
}

// ------------------------------------------------------ Inspección y Notas Técnicas

func (s *Server) listChecklists(c *Ctx) error {
	id, err := c.PathID("id")
	if err != nil {
		return err
	}
	rows, err := db.Rows(c.Context(), s.db, `
		SELECT ic.*, u.full_name AS inspector_name
		  FROM inspection_checklists ic JOIN users u ON u.id = ic.inspector_id
		 WHERE ic.order_id = $1 ORDER BY ic.id DESC`, id)
	if err != nil {
		return err
	}
	return c.OK(rows)
}

func (s *Server) createChecklist(c *Ctx) error {
	orderID, err := c.PathID("id")
	if err != nil {
		return err
	}
	var req struct {
		Items            map[string]any `json:"items"`
		OverallCondition string         `json:"overall_condition"`
		Summary          string         `json:"summary"`
	}
	if err := c.Bind(&req); err != nil {
		return err
	}
	if req.OverallCondition == "" {
		req.OverallCondition = "regular"
	}
	b, _ := json.Marshal(req.Items)
	if req.Items == nil {
		b = []byte("{}")
	}
	row, err := db.Row(c.Context(), s.db, `
		INSERT INTO inspection_checklists (order_id, inspector_id, items, overall_condition, summary)
		VALUES ($1,$2,$3,$4,$5) RETURNING *`, orderID, c.User.UserID, string(b), req.OverallCondition, emptyToNil(req.Summary))
	if err != nil {
		return err
	}
	return c.Created(row)
}

func (s *Server) listTechNotes(c *Ctx) error {
	id, err := c.PathID("id")
	if err != nil {
		return err
	}
	rows, err := db.Rows(c.Context(), s.db, `
		SELECT n.*, u.full_name AS author_name
		  FROM technical_notes n JOIN users u ON u.id = n.author_id
		 WHERE n.order_id = $1 ORDER BY n.id DESC`, id)
	if err != nil {
		return err
	}
	return c.OK(rows)
}

type techNoteReq struct {
	Findings        string `json:"findings"`
	RootCause       string `json:"root_cause"`
	WorkPerformed   string `json:"work_performed"`
	Recommendations string `json:"recommendations"`
	ParentNoteID    *int64 `json:"parent_note_id"`
}

func (s *Server) createTechNote(c *Ctx) error {
	orderID, err := c.PathID("id")
	if err != nil {
		return err
	}
	var req techNoteReq
	if err := c.Bind(&req); err != nil {
		return err
	}
	if strings.TrimSpace(req.Findings) == "" {
		return badRequest("Los hallazgos técnicos son obligatorios")
	}
	row, err := db.Row(c.Context(), s.db, `
		INSERT INTO technical_notes (order_id, author_id, findings, root_cause, work_performed, recommendations, parent_note_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING *`,
		orderID, c.User.UserID, strings.TrimSpace(req.Findings), emptyToNil(req.RootCause),
		emptyToNil(req.WorkPerformed), emptyToNil(req.Recommendations), req.ParentNoteID)
	if err != nil {
		return err
	}
	return c.Created(row)
}

func (s *Server) updateTechNote(c *Ctx) error {
	id, err := c.PathID("id")
	if err != nil {
		return err
	}
	note, err := db.Row(c.Context(), s.db, `SELECT * FROM technical_notes WHERE id = $1`, id)
	if err != nil {
		return err
	}
	lockHours := s.settings.Int(c.User.TenantID, "nota_bloqueo_horas", 24)
	if !domain.NoteEditable(note["created_at"].(time.Time), note["signed"] == true, lockHours, time.Now()) {
		return conflict("La nota técnica ya está firmada o superó el plazo de edición; cree una adenda")
	}
	var req techNoteReq
	if err := c.Bind(&req); err != nil {
		return err
	}
	row, err := db.Row(c.Context(), s.db, `
		UPDATE technical_notes SET findings=$2, root_cause=$3, work_performed=$4, recommendations=$5, updated_at=now()
		 WHERE id=$1 RETURNING *`,
		id, strings.TrimSpace(req.Findings), emptyToNil(req.RootCause), emptyToNil(req.WorkPerformed), emptyToNil(req.Recommendations))
	if err != nil {
		return err
	}
	return c.OK(row)
}

func (s *Server) signTechNote(c *Ctx) error {
	id, err := c.PathID("id")
	if err != nil {
		return err
	}
	var req struct {
		Password string `json:"password"`
	}
	if err := c.Bind(&req); err != nil {
		return err
	}
	u, err := db.Row(c.Context(), s.db, `SELECT password_hash FROM users WHERE id = $1`, c.User.UserID)
	if err != nil {
		return err
	}
	if !security.CheckPassword(str(u["password_hash"]), req.Password) {
		return badRequest("Contraseña incorrecta para firmar la nota técnica")
	}
	note, err := db.Row(c.Context(), s.db, `SELECT * FROM technical_notes WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if note["signed"] == true {
		return conflict("La nota ya se encuentra firmada")
	}
	sig := security.SHA256Hex(fmt.Sprint(id), str(note["findings"]), str(note["work_performed"]), fmt.Sprint(c.User.UserID), time.Now().UTC().Format(time.RFC3339))
	row, err := db.Row(c.Context(), s.db, `
		UPDATE technical_notes SET signed = TRUE, signed_at = now(), signature_hash = $2, updated_at = now()
		 WHERE id = $1 RETURNING *`, id, sig)
	if err != nil {
		return err
	}
	return c.OK(row)
}

// ------------------------------------------------------ Notificaciones y seguimiento

func (s *Server) notifyCustomer(ctx context.Context, customer map[string]any, orderID any, kind, subject, message string) {
	channel := str(customer["preferred_channel"])
	recipient := str(customer["phone"])
	if channel == "email" || recipient == "" {
		if e := str(customer["email"]); e != "" {
			channel, recipient = "email", e
		}
	}
	if recipient == "" {
		return
	}
	tid, _ := db.TenantID(ctx)
	job := bus.NotifyJob{
		TenantID: tid, CustomerID: i64(customer["id"]), OrderID: i64(orderID),
		Channel: channel, Kind: kind, Recipient: recipient, Subject: subject, Message: message,
	}
	if s.enqueueNotify(ctx, job) {
		return
	}
	s.deliverNotify(ctx, job)
}

func (s *Server) notifyOrder(ctx context.Context, orderID int64, kind string) error {
	o, err := db.Row(ctx, s.db, orderSelect+` WHERE o.id = $1`, orderID)
	if err != nil {
		return err
	}
	customer, err := db.Row(ctx, s.db, `SELECT * FROM customers WHERE id = $1`, o["customer_id"])
	if err != nil {
		return err
	}
	tid, _ := db.TenantID(ctx)
	taller := s.settings.Get(tid, "taller_nombre")
	var msg string
	switch kind {
	case "ingreso":
		msg = fmt.Sprintf("Hola %s, su vehículo %s (%s) ingresó a %s bajo la orden %s.",
			str(o["customer_name"]), str(o["brand"])+" "+str(o["model"]), str(o["plate"]), taller, str(o["order_number"]))
	case domain.StatusListoEntrega:
		msg = fmt.Sprintf("Hola %s, su vehículo %s (%s) de la orden %s está LISTO para entrega en %s.",
			str(o["customer_name"]), str(o["brand"])+" "+str(o["model"]), str(o["plate"]), str(o["order_number"]), str(o["branch_name"]))
	case domain.StatusEntregado:
		msg = fmt.Sprintf("Gracias por confiar en %s. Su orden %s fue entregada con %d días de garantía.",
			taller, str(o["order_number"]), i64(o["warranty_days"]))
	case domain.StatusCancelado:
		msg = fmt.Sprintf("Su orden %s en %s ha sido cancelada.", str(o["order_number"]), taller)
	default:
		msg = fmt.Sprintf("Actualización de su orden %s en %s: estado %s.", str(o["order_number"]), taller, kind)
	}
	s.notifyCustomer(ctx, customer, orderID, kind, "Orden "+str(o["order_number"])+" · "+taller, msg)
	return nil
}

func (s *Server) RunFollowUps(ctx context.Context) (int, error) {
	if s.db == nil {
		return 0, nil
	}
	tenants, err := db.Rows(db.WithoutTenant(ctx), s.db, `SELECT id FROM tenants WHERE active`)
	if err != nil {
		return 0, err
	}
	sent := 0
	for _, t := range tenants {
		tid := i64(t["id"])
		if !s.settings.Bool(tid, "recordatorios_activos") {
			continue
		}
		tctx := db.WithTenant(ctx, tid)
		rows, err := db.Rows(tctx, s.db, `
			SELECT id FROM service_orders
			 WHERE status = 'listo_entrega' AND NOT reminder_sent
			   AND updated_at <= now() - interval '2 hours'`)
		if err != nil {
			return sent, err
		}
		for _, r := range rows {
			id := i64(r["id"])
			if err := s.notifyOrder(tctx, id, domain.StatusListoEntrega); err == nil {
				_, _ = s.db.Exec(tctx, `UPDATE service_orders SET reminder_sent = TRUE WHERE id = $1`, id)
				sent++
			}
		}
	}
	return sent, nil
}

func (s *Server) StartFollowUpWorker(ctx context.Context) {
	go func() {
		t := time.NewTicker(5 * time.Minute)
		defer t.Stop()
		for {
			if n, err := s.RunFollowUps(ctx); err != nil {
				slog.Error("worker de seguimiento", "err", err)
			} else if n > 0 {
				slog.Info("notificaciones de seguimiento enviadas", "cantidad", n)
			}
			select {
			case <-ctx.Done():
				return
			case <-t.C:
			}
		}
	}()
}

func (s *Server) listNotifications(c *Ctx) error {
	rows, err := db.Rows(c.Context(), s.db, `
		SELECT n.*, c.full_name AS customer_name
		  FROM notifications n LEFT JOIN customers c ON c.id = n.customer_id
		 ORDER BY n.id DESC LIMIT $1`, c.QueryInt("limit", 200))
	if err != nil {
		return err
	}
	return c.OK(rows)
}

func (s *Server) runFollowUpsNow(c *Ctx) error {
	n, err := s.RunFollowUps(c.Context())
	if err != nil {
		return err
	}
	return c.OK(map[string]any{"sent": n})
}

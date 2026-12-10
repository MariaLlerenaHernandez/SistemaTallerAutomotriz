package api

import (
	"slices"
	"strings"
	"time"

	"sigo-taller/internal/db"
	"sigo-taller/internal/security"
)

func (s *Server) listUsers(c *Ctx) error {
	rows, err := db.Rows(c.Context(), s.db, `
		SELECT id, email, full_name, role, specialty, license_number, phone, color, mfa_enabled, active, last_login_at, created_at
		  FROM users ORDER BY id`)
	if err != nil {
		return err
	}
	return c.OK(rows)
}

func (s *Server) listStaff(c *Ctx) error {
	rows, err := db.Rows(c.Context(), s.db, `
		SELECT id, full_name, role, specialty, license_number, color
		  FROM users WHERE active AND role IN ('mecanico','recepcion','bodeguero') ORDER BY full_name`)
	if err != nil {
		return err
	}
	return c.OK(rows)
}

type userReq struct {
	Email         string `json:"email"`
	Password      string `json:"password"`
	FullName      string `json:"full_name"`
	Role          string `json:"role"`
	Specialty     string `json:"specialty"`
	LicenseNumber string `json:"license_number"`
	Phone         string `json:"phone"`
	Color         string `json:"color"`
	Active        *bool  `json:"active"`
}

func (s *Server) createUser(c *Ctx) error {
	var req userReq
	if err := c.Bind(&req); err != nil {
		return err
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if req.Email == "" || strings.TrimSpace(req.FullName) == "" {
		return badRequest("Correo y nombre completo son obligatorios")
	}
	if !slices.Contains(allRoles, req.Role) {
		return badRequest("Rol inválido")
	}
	if err := security.ValidatePasswordPolicy(req.Password); err != nil {
		return badRequest(err.Error())
	}
	hash, err := security.HashPassword(req.Password)
	if err != nil {
		return err
	}
	color := req.Color
	if color == "" {
		color = "#0d9488"
	}
	row, err := db.Row(c.Context(), s.db, `
		INSERT INTO users (email, password_hash, full_name, role, specialty, license_number, phone, color)
		VALUES ($1,$2,$3,$4,NULLIF($5,''),NULLIF($6,''),NULLIF($7,''),$8)
		RETURNING id, email, full_name, role, specialty, license_number, phone, color, active, created_at`,
		req.Email, hash, strings.TrimSpace(req.FullName), req.Role, req.Specialty, req.LicenseNumber, req.Phone, color)
	if err != nil {
		return err
	}
	c.Audit(row["id"], 0, map[string]any{"role": req.Role})
	return c.Created(row)
}

func (s *Server) updateUser(c *Ctx) error {
	id, err := c.PathID("id")
	if err != nil {
		return err
	}
	var req userReq
	if err := c.Bind(&req); err != nil {
		return err
	}
	if !slices.Contains(allRoles, req.Role) {
		return badRequest("Rol inválido")
	}
	active := true
	if req.Active != nil {
		active = *req.Active
	}
	row, err := db.Row(c.Context(), s.db, `
		UPDATE users SET full_name=$2, role=$3, specialty=NULLIF($4,''), license_number=NULLIF($5,''),
		       phone=NULLIF($6,''), color=COALESCE(NULLIF($7,''), color), active=$8
		 WHERE id=$1
		RETURNING id, email, full_name, role, specialty, license_number, phone, color, mfa_enabled, active`,
		id, strings.TrimSpace(req.FullName), req.Role, req.Specialty, req.LicenseNumber, req.Phone, req.Color, active)
	if err != nil {
		return err
	}
	return c.OK(row)
}

func (s *Server) resetUserPassword(c *Ctx) error {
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
	if err := security.ValidatePasswordPolicy(req.Password); err != nil {
		return badRequest(err.Error())
	}
	hash, err := security.HashPassword(req.Password)
	if err != nil {
		return err
	}
	res, err := s.db.Exec(c.Context(), `UPDATE users SET password_hash = $2 WHERE id = $1`, id, hash)
	if err != nil {
		return err
	}
	if res.RowsAffected() == 0 {
		return notFound("Usuario no encontrado")
	}
	return c.OK(map[string]any{"ok": true})
}

func (s *Server) getPublicSettings(c *Ctx) error {
	return c.OK(map[string]any{
		"taller_nombre":           s.settings.Get("taller_nombre"),
		"taller_iva":              s.settings.Float("taller_iva", 15),
		"descuento_max_sin_admin": s.settings.Float("descuento_max_sin_admin", 10),
		"mfa_obligatorio":         s.settings.Bool("mfa_obligatorio"),
	})
}

func (s *Server) listSettings(c *Ctx) error {
	rows, err := db.Rows(c.Context(), s.db, `SELECT key, value, description FROM settings ORDER BY key`)
	if err != nil {
		return err
	}
	return c.OK(rows)
}

func (s *Server) updateSettings(c *Ctx) error {
	var vals map[string]string
	if err := c.Bind(&vals); err != nil {
		return err
	}
	err := s.inTx(c.Context(), func(q db.Querier) error {
		for k, v := range vals {
			if _, err := q.Exec(c.Context(), `UPDATE settings SET value = $2 WHERE key = $1`, k, v); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	if err := s.LoadSettings(c.Context()); err != nil {
		return err
	}
	return c.OK(map[string]any{"ok": true})
}

func (s *Server) listCatalog(c *Ctx) error {
	name := c.R.PathValue("name")
	switch name {
	case "branches":
		rows, err := db.Rows(c.Context(), s.db, `SELECT * FROM branches ORDER BY id`)
		if err != nil {
			return err
		}
		return c.OK(rows)
	case "bays":
		rows, err := db.Rows(c.Context(), s.db, `
			SELECT b.*, br.name AS branch_name FROM bays b JOIN branches br ON br.id = b.branch_id ORDER BY b.id`)
		if err != nil {
			return err
		}
		return c.OK(rows)
	case "insurers":
		rows, err := db.Rows(c.Context(), s.db, `SELECT * FROM insurers ORDER BY id`)
		if err != nil {
			return err
		}
		return c.OK(rows)
	case "services":
		rows, err := db.Rows(c.Context(), s.db, `SELECT * FROM service_catalog ORDER BY category, name`)
		if err != nil {
			return err
		}
		return c.OK(rows)
	default:
		return notFound("Catálogo desconocido")
	}
}

func (s *Server) saveCatalog(c *Ctx) error {
	name := c.R.PathValue("name")
	idStr := c.R.PathValue("id")
	var body map[string]any
	if err := c.Bind(&body); err != nil {
		return err
	}
	active := true
	if v, ok := body["active"].(bool); ok {
		active = v
	}

	var row map[string]any
	var err error
	switch name {
	case "branches":
		if str(body["name"]) == "" {
			return badRequest("El nombre de la sucursal es obligatorio")
		}
		if idStr == "" {
			row, err = db.Row(c.Context(), s.db, `INSERT INTO branches (name, address, phone, active) VALUES ($1,$2,$3,$4) RETURNING *`,
				str(body["name"]), emptyToNil(str(body["address"])), emptyToNil(str(body["phone"])), active)
		} else {
			id, e := c.PathID("id")
			if e != nil {
				return e
			}
			row, err = db.Row(c.Context(), s.db, `UPDATE branches SET name=$2, address=$3, phone=$4, active=$5 WHERE id=$1 RETURNING *`,
				id, str(body["name"]), emptyToNil(str(body["address"])), emptyToNil(str(body["phone"])), active)
		}
	case "bays":
		if str(body["name"]) == "" || num(body["branch_id"]) <= 0 {
			return badRequest("Nombre y sucursal son obligatorios")
		}
		bayType := str(body["bay_type"])
		if bayType == "" {
			bayType = "mecanica_general"
		}
		if idStr == "" {
			row, err = db.Row(c.Context(), s.db, `INSERT INTO bays (branch_id, name, bay_type, active) VALUES ($1,$2,$3,$4) RETURNING *`,
				int64(num(body["branch_id"])), str(body["name"]), bayType, active)
		} else {
			id, e := c.PathID("id")
			if e != nil {
				return e
			}
			row, err = db.Row(c.Context(), s.db, `UPDATE bays SET branch_id=$2, name=$3, bay_type=$4, active=$5 WHERE id=$1 RETURNING *`,
				id, int64(num(body["branch_id"])), str(body["name"]), bayType, active)
		}
	case "insurers":
		if str(body["name"]) == "" {
			return badRequest("El nombre de la aseguradora es obligatorio")
		}
		if idStr == "" {
			row, err = db.Row(c.Context(), s.db, `INSERT INTO insurers (name, coverage_pct, phone, active) VALUES ($1,$2,$3,$4) RETURNING *`,
				str(body["name"]), num(body["coverage_pct"]), emptyToNil(str(body["phone"])), active)
		} else {
			id, e := c.PathID("id")
			if e != nil {
				return e
			}
			row, err = db.Row(c.Context(), s.db, `UPDATE insurers SET name=$2, coverage_pct=$3, phone=$4, active=$5 WHERE id=$1 RETURNING *`,
				id, str(body["name"]), num(body["coverage_pct"]), emptyToNil(str(body["phone"])), active)
		}
	case "services":
		if str(body["code"]) == "" || str(body["name"]) == "" || str(body["category"]) == "" {
			return badRequest("Código, nombre y categoría del servicio son obligatorios")
		}
		dur := int(num(body["duration_min"]))
		if dur <= 0 {
			dur = 60
		}
		if idStr == "" {
			row, err = db.Row(c.Context(), s.db, `
				INSERT INTO service_catalog (code, name, category, labor_price, parts_est_cost, duration_min, active)
				VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING *`,
				str(body["code"]), str(body["name"]), str(body["category"]), num(body["labor_price"]), num(body["parts_est_cost"]), dur, active)
		} else {
			id, e := c.PathID("id")
			if e != nil {
				return e
			}
			row, err = db.Row(c.Context(), s.db, `
				UPDATE service_catalog SET code=$2, name=$3, category=$4, labor_price=$5, parts_est_cost=$6, duration_min=$7, active=$8
				 WHERE id=$1 RETURNING *`,
				id, str(body["code"]), str(body["name"]), str(body["category"]), num(body["labor_price"]), num(body["parts_est_cost"]), dur, active)
		}
	default:
		return notFound("Catálogo desconocido")
	}
	if err != nil {
		return err
	}
	return c.OK(row)
}

func (s *Server) listAudit(c *Ctx) error {
	rows, err := db.Rows(c.Context(), s.db, `
		SELECT * FROM audit_log
		 WHERE ($1 = '' OR entity = $1) AND ($2 = '' OR action = $2)
		 ORDER BY id DESC LIMIT $3`,
		c.Query("entity"), c.Query("action"), c.QueryInt("limit", 200))
	if err != nil {
		return err
	}
	return c.OK(rows)
}

func (s *Server) backup(c *Ctx) error {
	tables := []string{"settings", "branches", "bays", "insurers", "service_catalog", "customers", "vehicles", "service_orders", "parts", "branch_stock"}
	out := map[string]any{"exported_at": time.Now().UTC(), "service": "sigo-taller"}
	for _, t := range tables {
		rows, err := db.Rows(c.Context(), s.db, `SELECT * FROM `+t)
		if err != nil {
			return err
		}
		out[t] = rows
	}
	c.action = "EXPORT_BACKUP"
	return c.OK(out)
}

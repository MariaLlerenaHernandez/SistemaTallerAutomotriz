package api

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"sigo-taller/internal/db"
	"sigo-taller/internal/domain"
)

// ------------------------------------------------------------------ Clientes

func (s *Server) listCustomers(c *Ctx) error {
	q := "%" + strings.ToLower(c.Query("q")) + "%"
	rows, err := db.Rows(c.Context(), s.db, `
		SELECT c.*, i.name AS insurer_name,
		       (SELECT count(*) FROM vehicles v WHERE v.customer_id = c.id AND v.active) AS vehicles_count
		  FROM customers c LEFT JOIN insurers i ON i.id = c.insurer_id
		 WHERE c.active AND ($1 = '%%' OR lower(c.full_name) LIKE $1 OR c.document_number LIKE $1 OR lower(COALESCE(c.email,'')) LIKE $1)
		 ORDER BY c.id DESC LIMIT $2`, q, c.QueryInt("limit", 100))
	if err != nil {
		return err
	}
	return c.OK(rows)
}

func (s *Server) getCustomer(c *Ctx) error {
	id, err := c.PathID("id")
	if err != nil {
		return err
	}
	row, err := db.Row(c.Context(), s.db, `
		SELECT c.*, i.name AS insurer_name FROM customers c LEFT JOIN insurers i ON i.id = c.insurer_id WHERE c.id = $1`, id)
	if err != nil {
		return err
	}
	vehicles, err := db.Rows(c.Context(), s.db, `SELECT * FROM vehicles WHERE customer_id = $1 AND active ORDER BY id DESC`, id)
	if err != nil {
		return err
	}
	row["vehicles"] = vehicles
	return c.OK(row)
}

type customerReq struct {
	FullName         string `json:"full_name"`
	DocumentType     string `json:"document_type"`
	DocumentNumber   string `json:"document_number"`
	Email            string `json:"email"`
	Phone            string `json:"phone"`
	Address          string `json:"address"`
	City             string `json:"city"`
	InsurerID        *int64 `json:"insurer_id"`
	PolicyNumber     string `json:"policy_number"`
	PreferredChannel string `json:"preferred_channel"`
	Notes            string `json:"notes"`
}

func (s *Server) createCustomer(c *Ctx) error {
	var req customerReq
	if err := c.Bind(&req); err != nil {
		return err
	}
	if strings.TrimSpace(req.FullName) == "" || strings.TrimSpace(req.DocumentNumber) == "" {
		return badRequest("Nombre completo y número de documento son obligatorios")
	}
	if req.DocumentType == "" {
		req.DocumentType = "cedula"
	}
	if req.PreferredChannel == "" {
		req.PreferredChannel = "whatsapp"
	}
	row, err := db.Row(c.Context(), s.db, `
		INSERT INTO customers (full_name, document_type, document_number, email, phone, address, city, insurer_id, policy_number, preferred_channel, notes, created_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12) RETURNING *`,
		strings.TrimSpace(req.FullName), req.DocumentType, strings.TrimSpace(req.DocumentNumber),
		emptyToNil(req.Email), emptyToNil(req.Phone), emptyToNil(req.Address), emptyToNil(req.City),
		req.InsurerID, emptyToNil(req.PolicyNumber), req.PreferredChannel, emptyToNil(req.Notes), c.User.UserID)
	if err != nil {
		return err
	}
	c.Audit(row["id"], 0, map[string]any{"document": req.DocumentNumber})
	return c.Created(row)
}

func (s *Server) updateCustomer(c *Ctx) error {
	id, err := c.PathID("id")
	if err != nil {
		return err
	}
	var req customerReq
	if err := c.Bind(&req); err != nil {
		return err
	}
	if strings.TrimSpace(req.FullName) == "" || strings.TrimSpace(req.DocumentNumber) == "" {
		return badRequest("Nombre completo y número de documento son obligatorios")
	}
	if req.PreferredChannel == "" {
		req.PreferredChannel = "whatsapp"
	}
	row, err := db.Row(c.Context(), s.db, `
		UPDATE customers SET full_name=$2, document_type=$3, document_number=$4, email=$5, phone=$6, address=$7, city=$8,
		       insurer_id=$9, policy_number=$10, preferred_channel=$11, notes=$12, updated_at=now()
		 WHERE id=$1 RETURNING *`,
		id, strings.TrimSpace(req.FullName), req.DocumentType, strings.TrimSpace(req.DocumentNumber),
		emptyToNil(req.Email), emptyToNil(req.Phone), emptyToNil(req.Address), emptyToNil(req.City),
		req.InsurerID, emptyToNil(req.PolicyNumber), req.PreferredChannel, emptyToNil(req.Notes))
	if err != nil {
		return err
	}
	return c.OK(row)
}

// ------------------------------------------------------------------ Vehículos

func (s *Server) listVehicles(c *Ctx) error {
	q := "%" + strings.ToLower(c.Query("q")) + "%"
	rows, err := db.Rows(c.Context(), s.db, `
		SELECT v.*, c.full_name AS customer_name, c.phone AS customer_phone
		  FROM vehicles v JOIN customers c ON c.id = v.customer_id
		 WHERE v.active AND ($1 = '%%' OR lower(v.plate) LIKE $1 OR lower(v.brand || ' ' || v.model) LIKE $1 OR lower(c.full_name) LIKE $1)
		 ORDER BY v.id DESC LIMIT $2`, q, c.QueryInt("limit", 100))
	if err != nil {
		return err
	}
	for _, r := range rows {
		r["alerts"] = domain.VehicleAlerts(r)
	}
	return c.OK(rows)
}

func (s *Server) getVehicle(c *Ctx) error {
	id, err := c.PathID("id")
	if err != nil {
		return err
	}
	row, err := db.Row(c.Context(), s.db, `
		SELECT v.*, c.full_name AS customer_name, c.phone AS customer_phone, c.email AS customer_email
		  FROM vehicles v JOIN customers c ON c.id = v.customer_id WHERE v.id = $1`, id)
	if err != nil {
		return err
	}
	row["alerts"] = domain.VehicleAlerts(row)
	c.Audit(id, id, nil)
	return c.OK(row)
}

type vehicleReq struct {
	CustomerID       int64  `json:"customer_id"`
	Plate            string `json:"plate"`
	VIN              string `json:"vin"`
	Brand            string `json:"brand"`
	Model            string `json:"model"`
	Year             int    `json:"year"`
	Color            string `json:"color"`
	EngineType       string `json:"engine_type"`
	FuelType         string `json:"fuel_type"`
	Transmission     string `json:"transmission"`
	CurrentMileage   int    `json:"current_mileage"`
	BrakeAlert       bool   `json:"brake_alert"`
	OilLeakAlert     bool   `json:"oil_leak_alert"`
	EngineLightAlert bool   `json:"engine_light_alert"`
	WarrantyActive   bool   `json:"warranty_active"`
	CriticalNotes    string `json:"critical_notes"`
}

func (s *Server) createVehicle(c *Ctx) error {
	var req vehicleReq
	if err := c.Bind(&req); err != nil {
		return err
	}
	req.Plate = domain.NormalizePlate(req.Plate)
	if req.CustomerID <= 0 || !domain.ValidPlate(req.Plate) || strings.TrimSpace(req.Brand) == "" || strings.TrimSpace(req.Model) == "" {
		return badRequest("Cliente, placa válida, marca y modelo son obligatorios")
	}
	if req.FuelType == "" {
		req.FuelType = "gasolina"
	}
	if req.Transmission == "" {
		req.Transmission = "manual"
	}
	if req.Year == 0 {
		req.Year = 2024
	}
	row, err := db.Row(c.Context(), s.db, `
		INSERT INTO vehicles (customer_id, plate, vin, brand, model, year, color, engine_type, fuel_type, transmission,
		                      current_mileage, brake_alert, oil_leak_alert, engine_light_alert, warranty_active, critical_notes, created_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17) RETURNING *`,
		req.CustomerID, req.Plate, emptyToNil(strings.ToUpper(req.VIN)), strings.TrimSpace(req.Brand), strings.TrimSpace(req.Model),
		req.Year, emptyToNil(req.Color), emptyToNil(req.EngineType), req.FuelType, req.Transmission,
		req.CurrentMileage, req.BrakeAlert, req.OilLeakAlert, req.EngineLightAlert, req.WarrantyActive, emptyToNil(req.CriticalNotes), c.User.UserID)
	if err != nil {
		return err
	}
	row["alerts"] = domain.VehicleAlerts(row)
	c.Audit(row["id"], i64(row["id"]), map[string]any{"plate": req.Plate})
	return c.Created(row)
}

func (s *Server) updateVehicle(c *Ctx) error {
	id, err := c.PathID("id")
	if err != nil {
		return err
	}
	var req vehicleReq
	if err := c.Bind(&req); err != nil {
		return err
	}
	req.Plate = domain.NormalizePlate(req.Plate)
	if !domain.ValidPlate(req.Plate) {
		return badRequest("Placa inválida")
	}
	row, err := db.Row(c.Context(), s.db, `
		UPDATE vehicles SET plate=$2, vin=$3, brand=$4, model=$5, year=$6, color=$7, engine_type=$8, fuel_type=$9,
		       transmission=$10, current_mileage=$11, brake_alert=$12, oil_leak_alert=$13, engine_light_alert=$14,
		       warranty_active=$15, critical_notes=$16, updated_at=now()
		 WHERE id=$1 RETURNING *`,
		id, req.Plate, emptyToNil(strings.ToUpper(req.VIN)), strings.TrimSpace(req.Brand), strings.TrimSpace(req.Model),
		req.Year, emptyToNil(req.Color), emptyToNil(req.EngineType), req.FuelType, req.Transmission,
		req.CurrentMileage, req.BrakeAlert, req.OilLeakAlert, req.EngineLightAlert, req.WarrantyActive, emptyToNil(req.CriticalNotes))
	if err != nil {
		return err
	}
	row["alerts"] = domain.VehicleAlerts(row)
	return c.OK(row)
}

func (s *Server) vehicleOrders(c *Ctx) error {
	id, err := c.PathID("id")
	if err != nil {
		return err
	}
	rows, err := db.Rows(c.Context(), s.db, orderSelect+` WHERE o.vehicle_id = $1 ORDER BY o.id DESC`, id)
	if err != nil {
		return err
	}
	return c.OK(rows)
}

// ------------------------------------------------------ Archivos cifrados AES

func (s *Server) listVehicleFiles(c *Ctx) error {
	id, err := c.PathID("id")
	if err != nil {
		return err
	}
	rows, err := db.Rows(c.Context(), s.db, `
		SELECT f.*, u.full_name AS uploaded_by_name
		  FROM vehicle_files f LEFT JOIN users u ON u.id = f.uploaded_by
		 WHERE f.vehicle_id = $1 ORDER BY f.id DESC`, id)
	if err != nil {
		return err
	}
	return c.OK(rows)
}

func (s *Server) uploadVehicleFile(c *Ctx) error {
	vehicleID, err := c.PathID("id")
	if err != nil {
		return err
	}
	if err := c.R.ParseMultipartForm(10 << 20); err != nil {
		return badRequest("Archivo inválido o superior a 10 MB")
	}
	file, hdr, err := c.R.FormFile("file")
	if err != nil {
		return badRequest("Debe adjuntar el campo 'file'")
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, 10<<20))
	if err != nil {
		return err
	}
	enc, err := s.files.Encrypt(raw)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(s.cfg.UploadDir, 0o750); err != nil {
		return err
	}
	sum := sha256.Sum256(enc)
	name := fmt.Sprintf("v%d_%s.enc", vehicleID, hex.EncodeToString(sum[:8]))
	fullPath := filepath.Join(s.cfg.UploadDir, name)
	if err := os.WriteFile(fullPath, enc, 0o600); err != nil {
		return err
	}
	cat := c.R.FormValue("category")
	if cat == "" {
		cat = "ingreso"
	}
	mimeType := hdr.Header.Get("Content-Type")
	if mimeType == "" {
		mimeType = http.DetectContentType(raw)
	}
	row, err := db.Row(c.Context(), s.db, `
		INSERT INTO vehicle_files (vehicle_id, category, filename, mime_type, size_bytes, storage_path, description, uploaded_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING *`,
		vehicleID, cat, filepath.Base(hdr.Filename), mimeType, len(raw), name, emptyToNil(c.R.FormValue("description")), c.User.UserID)
	if err != nil {
		return err
	}
	c.Audit(row["id"], vehicleID, map[string]any{"filename": hdr.Filename})
	return c.Created(row)
}

func (s *Server) downloadVehicleFile(c *Ctx) error {
	id, err := c.PathID("id")
	if err != nil {
		return err
	}
	f, err := db.Row(c.Context(), s.db, `SELECT * FROM vehicle_files WHERE id = $1`, id)
	if err != nil {
		return err
	}
	enc, err := os.ReadFile(filepath.Join(s.cfg.UploadDir, filepath.Base(str(f["storage_path"]))))
	if err != nil {
		return notFound("Archivo no disponible en almacenamiento")
	}
	plain, err := s.files.Decrypt(enc)
	if err != nil {
		return err
	}
	c.Audit(id, i64(f["vehicle_id"]), nil)
	c.W.Header().Set("Content-Type", str(f["mime_type"]))
	c.W.Header().Set("Content-Disposition", fmt.Sprintf(`inline; filename="%s"`, filepath.Base(str(f["filename"]))))
	c.status = 200
	_, err = c.W.Write(plain)
	return err
}

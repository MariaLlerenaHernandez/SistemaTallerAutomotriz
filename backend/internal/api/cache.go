package api

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"sigo-taller/internal/bus"
	"sigo-taller/internal/db"
)

func cacheKey(ctx context.Context, prefix, extra string) string {
	tid, _ := db.TenantID(ctx)
	return fmt.Sprintf("%s:%d:%s", prefix, tid, extra)
}

func (s *Server) serveCached(c *Ctx, key string, ttl time.Duration, load func() (any, error)) error {
	if raw, ok := s.cacheGet(c.Context(), key); ok {
		c.W.Header().Set("X-Cache", "HIT")
		return c.JSON(200, json.RawMessage(raw))
	}
	v, err := load()
	if err != nil {
		return err
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	s.cacheSet(c.Context(), key, raw, ttl)
	c.W.Header().Set("X-Cache", "MISS")
	return c.JSON(200, json.RawMessage(raw))
}

func (s *Server) cacheGet(ctx context.Context, key string) ([]byte, bool) {
	if s.bus == nil {
		return nil, false
	}
	return s.bus.Get(ctx, key)
}

func (s *Server) cacheSet(ctx context.Context, key string, val []byte, ttl time.Duration) {
	if s.bus == nil {
		return
	}
	s.bus.Set(ctx, key, val, ttl)
}

func (s *Server) dropCatalogCache(ctx context.Context, name string) {
	if s.bus == nil {
		return
	}
	s.bus.Del(ctx, cacheKey(ctx, "cat", name))
}

func (s *Server) enqueueNotify(ctx context.Context, job bus.NotifyJob) bool {
	if s.bus == nil || !s.bus.Enabled() || job.TenantID <= 0 {
		return false
	}
	if err := s.bus.Enqueue(ctx, job); err != nil {
		slog.Warn("no se pudo encolar notificación, se envía en línea", "err", err)
		return false
	}
	return true
}

func (s *Server) deliverNotify(ctx context.Context, job bus.NotifyJob) {
	provider, ref, err := s.notifier.Send(ctx, job.Channel, job.Recipient, job.Subject, job.Message)
	status := "enviado"
	if err != nil {
		status = "fallido"
		ref = truncate("ERROR: "+err.Error(), 240)
		slog.Error("notificación fallida", "recipient", job.Recipient, "err", err)
	}
	if s.db == nil {
		return
	}
	_, _ = s.db.Exec(ctx, `
		INSERT INTO notifications (customer_id, order_id, channel, kind, recipient, message, status, provider, provider_ref)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		job.CustomerID, job.OrderID, job.Channel, job.Kind, job.Recipient, job.Message, status, provider, ref)
}

func (s *Server) StartNotifyWorker(ctx context.Context) {
	if s.bus == nil || !s.bus.Enabled() {
		return
	}
	go func() {
		slog.Info("worker de cola de notificaciones activo", "cola", "sigo:notify")
		for {
			job, err := s.bus.Pop(ctx)
			if ctx.Err() != nil {
				return
			}
			if err != nil {
				slog.Error("cola de notificaciones", "err", err)
				time.Sleep(time.Second)
				continue
			}
			if job == nil {
				continue
			}
			s.deliverNotify(db.WithTenant(context.Background(), job.TenantID), *job)
		}
	}()
}

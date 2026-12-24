// SIGO-Taller · API REST del Sistema Integral de Gestión de Taller Automotriz.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"sigo-taller/internal/api"
	"sigo-taller/internal/bus"
	"sigo-taller/internal/db"
	"sigo-taller/internal/security"
)

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// loadDotEnv carga variables desde .env sin sobrescribir las ya definidas.
func loadDotEnv() {
	for _, p := range []string{".env", "../.env"} {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			k, v, ok := strings.Cut(line, "=")
			if !ok || strings.HasPrefix(line, "#") {
				continue
			}
			k, v = strings.TrimSpace(k), strings.Trim(strings.TrimSpace(v), `"'`)
			if _, exists := os.LookupEnv(k); !exists && v != "" {
				_ = os.Setenv(k, v)
			}
		}
		return
	}
}

func main() {
	loadDotEnv()
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	tz := env("APP_TIMEZONE", "America/Guayaquil")
	loc, err := time.LoadLocation(tz)
	if err != nil {
		slog.Warn("zona horaria no disponible, se usa UTC-5 fija", "tz", tz)
		loc = time.FixedZone("UTC-5", -5*3600)
	}
	time.Local = loc

	secret := env("JWT_SECRET", "")
	if secret == "" {
		secret = security.RandomToken(48)
		slog.Warn("JWT_SECRET no definido: se generó un secreto aleatorio temporal")
	}
	fileKey := env("FILE_ENCRYPTION_KEY", secret)

	pool, err := db.Connect(ctx, env("DATABASE_URL", "postgres://sigo:sigo_taller_2026@localhost:5436/sigo_taller?sslmode=disable"), tz)
	if err != nil {
		slog.Error("base de datos", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	created, err := db.Migrate(ctx, pool, api.SeedUsers(env("DEMO_PASSWORD", "Taller2026!")))
	if err != nil {
		slog.Error("migración", "err", err)
		os.Exit(1)
	}
	if created {
		slog.Info("base de datos inicializada con esquema y datos de demostración")
	}
	if err := db.Upgrade(ctx, pool); err != nil {
		slog.Error("migración", "err", err)
		os.Exit(1)
	}

	cipher, err := security.NewFileCipher(fileKey)
	if err != nil {
		slog.Error("cifrado", "err", err)
		os.Exit(1)
	}

	var smtpCfg *api.SMTPConfig
	if os.Getenv("SMTP_USER") != "" && os.Getenv("SMTP_PASSWORD") != "" {
		smtpCfg = &api.SMTPConfig{
			Host: env("SMTP_HOST", "smtp.gmail.com"), Port: env("SMTP_PORT", "587"),
			User: os.Getenv("SMTP_USER"), Password: os.Getenv("SMTP_PASSWORD"),
			From: os.Getenv("SMTP_FROM"), FromName: env("SMTP_FROM_NAME", "SIGO-Taller"),
		}
	}
	notifier := api.NewGatewayNotifier(smtpCfg)

	rdb := bus.Open(env("REDIS_URL", ""))
	if rdb.Enabled() {
		if err := rdb.Ping(ctx); err != nil {
			slog.Warn("redis no disponible; la API sigue sin caché ni cola", "err", err)
			rdb = bus.Open("")
		} else {
			slog.Info("redis listo", "cache", "catalogo,dashboard", "cola", "sigo:notify")
		}
	}

	srv := api.New(pool, api.Config{
		JWTSecret:     []byte(secret),
		TokenTTL:      8 * time.Hour,
		UploadDir:     env("UPLOAD_DIR", "./uploads"),
		AllowedOrigin: env("CORS_ORIGIN", "http://localhost:5173"),
		StaticDir:     env("STATIC_DIR", ""),
		Location:      loc,
		Notifier:      notifier,
		Bus:           rdb,
	}, cipher)
	if err := srv.LoadSettings(ctx); err != nil {
		slog.Error("configuración", "err", err)
		os.Exit(1)
	}
	srv.StartFollowUpWorker(ctx)
	srv.StartNotifyWorker(ctx)

	httpSrv := &http.Server{
		Addr:              ":" + env("PORT", "8080"),
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	go func() {
		slog.Info("API escuchando", "addr", httpSrv.Addr, "docs", "/api/docs")
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("servidor", "err", err)
			stop()
		}
	}()
	<-ctx.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(shutdown)
	slog.Info("servidor detenido")
}

package db

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type tenantCtxKey struct{}

// WithTenant marca el contexto para que Scoped aplique RLS de esa empresa.
func WithTenant(ctx context.Context, tenantID int64) context.Context {
	return context.WithValue(ctx, tenantCtxKey{}, tenantID)
}

// WithoutTenant quita el aislamiento (migraciones y carga global de settings).
func WithoutTenant(ctx context.Context) context.Context {
	return context.WithValue(ctx, tenantCtxKey{}, int64(0))
}

// TenantID devuelve la empresa activa en el contexto.
func TenantID(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(tenantCtxKey{}).(int64)
	return id, ok && id > 0
}

// Scoped ejecuta SQL de la API. Con tenant en el contexto usa el rol sigo_app,
// sujeto a las políticas RLS. Sin tenant conserva el rol de migración.
type Scoped struct {
	Pool *pgxpool.Pool
}

func NewScoped(pool *pgxpool.Pool) *Scoped { return &Scoped{Pool: pool} }

func (p *Scoped) Ping(ctx context.Context) error {
	if p == nil || p.Pool == nil {
		return errors.New("sin base de datos")
	}
	return p.Pool.Ping(ctx)
}

func (p *Scoped) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	if _, ok := TenantID(ctx); !ok {
		if p == nil || p.Pool == nil {
			return pgconn.CommandTag{}, errors.New("sin base de datos")
		}
		return p.Pool.Exec(ctx, sql, args...)
	}
	conn, release, err := p.acquireTenant(ctx)
	if err != nil {
		return pgconn.CommandTag{}, err
	}
	defer release()
	return conn.Exec(ctx, sql, args...)
}

func (p *Scoped) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	if _, ok := TenantID(ctx); !ok {
		if p == nil || p.Pool == nil {
			return nil, errors.New("sin base de datos")
		}
		return p.Pool.Query(ctx, sql, args...)
	}
	conn, release, err := p.acquireTenant(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := conn.Query(ctx, sql, args...)
	if err != nil {
		release()
		return nil, err
	}
	return &ownedRows{Rows: rows, release: release}, nil
}

func (p *Scoped) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	return &tenantRow{p: p, ctx: ctx, sql: sql, args: args}
}

func (p *Scoped) Begin(ctx context.Context) (pgx.Tx, error) {
	if p == nil || p.Pool == nil {
		return nil, errors.New("sin base de datos")
	}
	tx, err := p.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	id, ok := TenantID(ctx)
	if !ok {
		return tx, nil
	}
	if _, err = tx.Exec(ctx, `SELECT set_config('app.tenant_id', $1, true)`, strconv.FormatInt(id, 10)); err != nil {
		_ = tx.Rollback(ctx)
		return nil, err
	}
	if _, err = tx.Exec(ctx, `SET LOCAL ROLE sigo_app`); err != nil {
		_ = tx.Rollback(ctx)
		return nil, err
	}
	return tx, nil
}

func (p *Scoped) acquireTenant(ctx context.Context) (*pgxpool.Conn, func(), error) {
	id, ok := TenantID(ctx)
	if !ok || p == nil || p.Pool == nil {
		return nil, nil, errors.New("sin empresa activa")
	}
	conn, err := p.Pool.Acquire(ctx)
	if err != nil {
		return nil, nil, err
	}
	release := func() {
		rctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_, _ = conn.Exec(rctx, `RESET ROLE`)
		_, _ = conn.Exec(rctx, `SELECT set_config('app.tenant_id', '', false)`)
		conn.Release()
	}
	if _, err = conn.Exec(ctx, `SELECT set_config('app.tenant_id', $1, false)`, strconv.FormatInt(id, 10)); err != nil {
		release()
		return nil, nil, err
	}
	if _, err = conn.Exec(ctx, `SET ROLE sigo_app`); err != nil {
		release()
		return nil, nil, err
	}
	return conn, release, nil
}

type ownedRows struct {
	pgx.Rows
	release func()
	once    sync.Once
}

func (o *ownedRows) Close() {
	o.Rows.Close()
	o.once.Do(o.release)
}

type tenantRow struct {
	p    *Scoped
	ctx  context.Context
	sql  string
	args []any
}

func (r *tenantRow) Scan(dest ...any) error {
	rows, err := r.p.Query(r.ctx, r.sql, r.args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return err
		}
		return pgx.ErrNoRows
	}
	return rows.Scan(dest...)
}

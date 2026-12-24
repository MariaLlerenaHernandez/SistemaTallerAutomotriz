// Package bus habla con Redis: caché de lecturas calientes y cola de notificaciones.
// Si Redis no está configurado, Enabled es false y la API sigue en línea.
package bus

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

const notifyKey = "sigo:notify"

type Bus struct {
	rdb *redis.Client
}

type NotifyJob struct {
	TenantID   int64  `json:"tenant_id"`
	CustomerID int64  `json:"customer_id"`
	OrderID    int64  `json:"order_id"`
	Channel    string `json:"channel"`
	Kind       string `json:"kind"`
	Recipient  string `json:"recipient"`
	Subject    string `json:"subject"`
	Message    string `json:"message"`
}

func Open(url string) *Bus {
	if url == "" {
		return &Bus{}
	}
	opt, err := redis.ParseURL(url)
	if err != nil {
		opt = &redis.Options{Addr: url}
	}
	return &Bus{rdb: redis.NewClient(opt)}
}

func (b *Bus) Enabled() bool { return b != nil && b.rdb != nil }

func (b *Bus) Ping(ctx context.Context) error {
	if !b.Enabled() {
		return errors.New("redis apagado")
	}
	return b.rdb.Ping(ctx).Err()
}

func (b *Bus) Get(ctx context.Context, key string) ([]byte, bool) {
	if !b.Enabled() {
		return nil, false
	}
	v, err := b.rdb.Get(ctx, "sigo:cache:"+key).Bytes()
	if err != nil {
		return nil, false
	}
	return v, true
}

func (b *Bus) Set(ctx context.Context, key string, val []byte, ttl time.Duration) {
	if !b.Enabled() {
		return
	}
	_ = b.rdb.Set(ctx, "sigo:cache:"+key, val, ttl).Err()
}

func (b *Bus) Del(ctx context.Context, key string) {
	if !b.Enabled() {
		return
	}
	_ = b.rdb.Del(ctx, "sigo:cache:"+key).Err()
}

func (b *Bus) Enqueue(ctx context.Context, job NotifyJob) error {
	if !b.Enabled() {
		return errors.New("redis apagado")
	}
	raw, err := json.Marshal(job)
	if err != nil {
		return err
	}
	return b.rdb.RPush(ctx, notifyKey, raw).Err()
}

// Pop espera hasta 2s. Sin trabajo devuelve nil, nil.
func (b *Bus) Pop(ctx context.Context) (*NotifyJob, error) {
	if !b.Enabled() {
		return nil, errors.New("redis apagado")
	}
	res, err := b.rdb.BLPop(ctx, 2*time.Second, notifyKey).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil
		}
		return nil, err
	}
	if len(res) < 2 {
		return nil, nil
	}
	var job NotifyJob
	if err := json.Unmarshal([]byte(res[1]), &job); err != nil {
		return nil, nil
	}
	return &job, nil
}

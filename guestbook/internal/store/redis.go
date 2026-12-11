package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	entriesKey = "guestbook:entries" // list of JSON entries, newest first
	nextIDKey  = "guestbook:next-id"
)

// Redis stores entries in a Redis list.
type Redis struct {
	c *redis.Client
}

// NewRedis connects to the Redis server at addr (host:port).
func NewRedis(addr string) *Redis {
	return &Redis{c: redis.NewClient(&redis.Options{Addr: addr})}
}

func (r *Redis) Add(ctx context.Context, e Entry) (Entry, error) {
	id, err := r.c.Incr(ctx, nextIDKey).Result()
	if err != nil {
		return Entry{}, fmt.Errorf("next id: %w", err)
	}
	e.ID = id
	e.CreatedAt = time.Now().UTC()
	b, err := json.Marshal(e)
	if err != nil {
		return Entry{}, err
	}
	if err := r.c.LPush(ctx, entriesKey, b).Err(); err != nil {
		return Entry{}, fmt.Errorf("store entry: %w", err)
	}
	return e, nil
}

func (r *Redis) List(ctx context.Context, limit int) ([]Entry, error) {
	raw, err := r.c.LRange(ctx, entriesKey, 0, int64(limit-1)).Result()
	if err != nil {
		return nil, fmt.Errorf("list entries: %w", err)
	}
	out := make([]Entry, 0, len(raw))
	for _, s := range raw {
		var e Entry
		if err := json.Unmarshal([]byte(s), &e); err != nil {
			return nil, fmt.Errorf("decode entry: %w", err)
		}
		out = append(out, e)
	}
	return out, nil
}

func (r *Redis) Delete(ctx context.Context, id int64) (bool, error) {
	// Scan and remove in one Redis operation so concurrent changes cannot make
	// us remove a different entry with the same serialized value.
	const script = `
local entries = redis.call('LRANGE', KEYS[1], 0, -1)
for _, raw in ipairs(entries) do
  local entry = cjson.decode(raw)
  if tonumber(entry.id) == tonumber(ARGV[1]) then
    redis.call('LREM', KEYS[1], 1, raw)
    return 1
  end
end
return 0
`
	n, err := r.c.Eval(ctx, script, []string{entriesKey}, id).Int()
	if err != nil {
		return false, fmt.Errorf("delete entry: %w", err)
	}
	return n == 1, nil
}

func (r *Redis) Ping(ctx context.Context) error { return r.c.Ping(ctx).Err() }

// Close closes the connection pool.
func (r *Redis) Close() error { return r.c.Close() }

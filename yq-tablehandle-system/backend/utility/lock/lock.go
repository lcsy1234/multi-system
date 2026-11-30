// Package lock provides Redis-based distributed locks.
//
// A lock is one Redis key. Acquiring is a single atomic `SET key <token> NX PX
// <ttl>`, so only one holder can own the key and a crashed holder's lock
// expires on its own. Unlocking and refreshing run Lua scripts that compare the
// caller's random token first, so a lock that expired and was re-acquired by
// somebody else is never released or extended by its previous holder.
//
//	l := lock.New("order:create:" + orderId)
//	if err := l.Lock(ctx); err != nil {
//		return err
//	}
//	defer l.Unlock(ctx)
//
// The Redis instance is resolved like g.Redis: New uses the default group,
// while NewWithRedis("order") uses the redis.order configuration group.
package lock

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/gogf/gf/v2/container/gvar"
	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/frame/g"
)

// Errors reported by Lock.
var (
	// ErrNotAcquired is returned by Lock when the lock is still held by
	// another owner when WaitTimeout elapses.
	ErrNotAcquired = errors.New("lock: not acquired")
	// ErrNotHeld is returned by Unlock, Refresh or Do when this Lock object
	// does not hold the lock: it was never acquired, already released, or its
	// TTL elapsed and another owner took it over.
	ErrNotHeld = errors.New("lock: not held")
)

const (
	// DefaultTTL is how long an acquired lock stays valid without a Refresh.
	DefaultTTL = 10 * time.Second
	// DefaultWaitTimeout is how long Lock blocks by default. Use
	// WithWaitTimeout(0) to wait until the context is done instead.
	DefaultWaitTimeout = 5 * time.Second
	// DefaultRetryInterval is the delay between acquisition attempts.
	DefaultRetryInterval = 100 * time.Millisecond
)

// The scripts make release and refresh owner-safe: an expired lock that was
// acquired by another owner has a different token, so the operation is a no-op.
const (
	unlockScript = `if redis.call("GET", KEYS[1]) == ARGV[1] then
	return redis.call("DEL", KEYS[1])
end
return 0`

	refreshScript = `if redis.call("GET", KEYS[1]) == ARGV[1] then
	return redis.call("PEXPIRE", KEYS[1], ARGV[2])
end
return 0`
)

// RedisClient is the subset of Redis commands used by Lock. *gredis.Redis
// implements it; tests can supply their own client.
type RedisClient interface {
	Set(ctx context.Context, key string, value any, option ...gredis.SetOption) (*gvar.Var, error)
	Get(ctx context.Context, key string) (*gvar.Var, error)
	Eval(ctx context.Context, script string, numKeys int64, keys []string, args []any) (*gvar.Var, error)
}

// Lock is a distributed lock on a single Redis key. A Lock object holds at
// most one acquisition at a time; use one object per owner.
type Lock struct {
	redis         RedisClient
	key           string
	ttl           time.Duration
	waitTimeout   time.Duration
	retryInterval time.Duration
	customToken   string

	mu    sync.Mutex
	token string // Owner token while the lock is held.
}

// Option customizes a Lock.
type Option func(*Lock)

// WithTTL sets how long the lock stays valid without a Refresh. It should
// comfortably exceed the time the critical section normally takes.
func WithTTL(ttl time.Duration) Option {
	return func(l *Lock) {
		if ttl > 0 {
			l.ttl = ttl
		}
	}
}

// WithWaitTimeout sets how long Lock blocks while another owner holds the
// lock. Zero waits until the context is done.
func WithWaitTimeout(timeout time.Duration) Option {
	return func(l *Lock) {
		if timeout >= 0 {
			l.waitTimeout = timeout
		}
	}
}

// WithRetryInterval sets the delay between acquisition attempts.
func WithRetryInterval(interval time.Duration) Option {
	return func(l *Lock) {
		if interval > 0 {
			l.retryInterval = interval
		}
	}
}

// WithToken overrides the random token generated for each acquisition. It is
// useful when the lock must be released from another process or after a
// restart. The token must be unique to the owner.
func WithToken(token string) Option {
	return func(l *Lock) {
		l.customToken = token
	}
}

// New creates a lock on the default Redis group (redis.default), resolved on
// first use like g.Redis. It panics if Redis is not configured.
func New(key string, opts ...Option) *Lock {
	return NewWithClient(g.Redis(), key, opts...)
}

// NewWithRedis creates a lock on the named Redis configuration group, e.g.
// NewWithRedis("order", key) uses redis.order. It panics if the group is not
// configured.
func NewWithRedis(redisName, key string, opts ...Option) *Lock {
	if redisName == "" {
		return New(key, opts...)
	}
	return NewWithClient(g.Redis(redisName), key, opts...)
}

// NewWithClient creates a lock on an existing Redis client.
func NewWithClient(client RedisClient, key string, opts ...Option) *Lock {
	l := &Lock{
		redis:         client,
		key:           key,
		ttl:           DefaultTTL,
		waitTimeout:   DefaultWaitTimeout,
		retryInterval: DefaultRetryInterval,
	}
	for _, opt := range opts {
		opt(l)
	}
	return l
}

// Key returns the Redis key backing the lock.
func (l *Lock) Key() string {
	return l.key
}

// TTL returns the lock's time to live.
func (l *Lock) TTL() time.Duration {
	return l.ttl
}

// Token returns the owner token of the current acquisition, or "" if the lock
// is not held by this object.
func (l *Lock) Token() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.token
}

// TryLock makes one acquisition attempt without waiting. It returns true when
// this object now holds the lock.
func (l *Lock) TryLock(ctx context.Context) (bool, error) {
	if err := l.validate(); err != nil {
		return false, err
	}
	token, err := l.newToken()
	if err != nil {
		return false, err
	}

	px := l.ttl.Milliseconds()
	if px <= 0 {
		px = 1
	}
	value, err := l.redis.Set(ctx, l.key, token, gredis.SetOption{
		TTLOption: gredis.TTLOption{PX: &px},
		NX:        true,
	})
	if err != nil {
		return false, fmt.Errorf("lock %q: set: %w", l.key, err)
	}
	// With NX set, Redis replies nil when the key already exists.
	if value == nil || value.IsNil() {
		return false, nil
	}

	l.mu.Lock()
	l.token = token
	l.mu.Unlock()
	return true, nil
}

// Lock blocks until it acquires the lock, another owner releases it, or the
// wait timeout / context deadline is reached. It returns ErrNotAcquired on
// timeout and the context error when ctx is done.
func (l *Lock) Lock(ctx context.Context) error {
	if err := l.validate(); err != nil {
		return err
	}
	var deadline time.Time
	if l.waitTimeout > 0 {
		deadline = time.Now().Add(l.waitTimeout)
	}
	for {
		acquired, err := l.TryLock(ctx)
		if err != nil {
			return err
		}
		if acquired {
			return nil
		}

		wait := l.retryInterval
		if !deadline.IsZero() {
			remaining := time.Until(deadline)
			if remaining <= 0 {
				return fmt.Errorf("lock %q: %w within %s", l.key, ErrNotAcquired, l.waitTimeout)
			}
			if remaining < wait {
				wait = remaining
			}
		}

		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return fmt.Errorf("lock %q: %w", l.key, ctx.Err())
		case <-timer.C:
		}
	}
}

// Unlock releases the lock if this object still owns it. It returns ErrNotHeld
// when the lock was never acquired, already released, or expired and taken
// over by another owner.
func (l *Lock) Unlock(ctx context.Context) error {
	l.mu.Lock()
	token := l.token
	l.mu.Unlock()
	if token == "" {
		return fmt.Errorf("lock %q: %w", l.key, ErrNotHeld)
	}

	released, err := l.redis.Eval(ctx, unlockScript, 1, []string{l.key}, []any{token})
	if err != nil {
		return fmt.Errorf("lock %q: unlock: %w", l.key, err)
	}
	l.clearToken(token)
	if released == nil || released.Int64() == 0 {
		return fmt.Errorf("lock %q: %w (expired or taken over by another owner)", l.key, ErrNotHeld)
	}
	return nil
}

// Refresh extends the lock's TTL when this object still owns it. It returns
// false when the lock was lost (expired or taken over); the caller should stop
// treating the critical section as protected at that point.
func (l *Lock) Refresh(ctx context.Context) (bool, error) {
	if err := l.validate(); err != nil {
		return false, err
	}
	l.mu.Lock()
	token := l.token
	l.mu.Unlock()
	if token == "" {
		return false, fmt.Errorf("lock %q: %w", l.key, ErrNotHeld)
	}

	px := l.ttl.Milliseconds()
	if px <= 0 {
		px = 1
	}
	extended, err := l.redis.Eval(ctx, refreshScript, 1, []string{l.key}, []any{token, px})
	if err != nil {
		return false, fmt.Errorf("lock %q: refresh: %w", l.key, err)
	}
	if extended == nil || extended.Int64() == 0 {
		l.clearToken(token)
		return false, nil
	}
	return true, nil
}

// IsLocked reports whether the key currently exists, regardless of its owner.
func (l *Lock) IsLocked(ctx context.Context) (bool, error) {
	if err := l.validate(); err != nil {
		return false, err
	}
	value, err := l.redis.Get(ctx, l.key)
	if err != nil {
		return false, fmt.Errorf("lock %q: get: %w", l.key, err)
	}
	return value != nil && !value.IsNil() && value.String() != "", nil
}

// Do acquires the lock, runs fn, and releases the lock afterwards, including
// when fn panics. An unlock failure is returned only when fn itself succeeded.
func (l *Lock) Do(ctx context.Context, fn func(ctx context.Context) error) (err error) {
	if err = l.Lock(ctx); err != nil {
		return err
	}
	defer func() {
		if unlockErr := l.Unlock(ctx); unlockErr != nil && err == nil {
			err = unlockErr
		}
	}()
	return fn(ctx)
}

// WithLock is Do with a lock created on the default Redis group.
func WithLock(ctx context.Context, key string, fn func(ctx context.Context) error, opts ...Option) error {
	return New(key, opts...).Do(ctx, fn)
}

func (l *Lock) validate() error {
	if l.redis == nil {
		return errors.New("lock: redis client is nil")
	}
	if l.key == "" {
		return errors.New("lock: key is empty")
	}
	return nil
}

func (l *Lock) newToken() (string, error) {
	if l.customToken != "" {
		return l.customToken, nil
	}
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", fmt.Errorf("lock: generate token: %w", err)
	}
	return hex.EncodeToString(buf[:]), nil
}

// clearToken forgets the owner token, but only if it is still the one that was
// passed in: another goroutine may have re-acquired the lock in the meantime.
func (l *Lock) clearToken(token string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.token == token {
		l.token = ""
	}
}

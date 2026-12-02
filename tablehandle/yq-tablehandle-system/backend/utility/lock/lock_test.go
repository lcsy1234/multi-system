package lock

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/gogf/gf/v2/database/gredis"
)

const testRedisAddr = "127.0.0.1:6379"

// newTestClient connects to a local Redis (override with REDIS_ADDR) and skips
// the test when none is reachable, so `go test ./...` works without Redis.
func newTestClient(t *testing.T) *gredis.Redis {
	t.Helper()
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = testRedisAddr
	}
	client, err := gredis.New(&gredis.Config{Address: addr})
	if err != nil {
		t.Fatalf("create redis client: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if _, err = client.Do(ctx, "ping"); err != nil {
		t.Skipf("redis at %s is unavailable: %v", addr, err)
	}
	return client
}

// testLock returns a lock with a per-test key and removes the key when done.
func testLock(t *testing.T, client *gredis.Redis, opts ...Option) *Lock {
	t.Helper()
	key := fmt.Sprintf("gf-template:lock:test:%s:%d", t.Name(), time.Now().UnixNano())
	t.Cleanup(func() {
		_, _ = client.Del(context.Background(), key)
	})
	return NewWithClient(client, key, opts...)
}

func testContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 5*time.Second)
}

func TestTryLockIsExclusive(t *testing.T) {
	client := newTestClient(t)
	ctx, cancel := testContext()
	defer cancel()

	first := testLock(t, client)
	second := testLockOnSameKey(t, client, first)

	acquired, err := first.TryLock(ctx)
	if err != nil {
		t.Fatalf("first TryLock: %v", err)
	}
	if !acquired {
		t.Fatal("first TryLock did not acquire the free lock")
	}
	if first.Token() == "" {
		t.Fatal("acquired lock has an empty token")
	}

	acquired, err = second.TryLock(ctx)
	if err != nil {
		t.Fatalf("second TryLock: %v", err)
	}
	if acquired {
		t.Fatal("second TryLock acquired a lock held by the first owner")
	}

	if err = first.Unlock(ctx); err != nil {
		t.Fatalf("first Unlock: %v", err)
	}
	if acquired, err = second.TryLock(ctx); err != nil || !acquired {
		t.Fatalf("second TryLock after release = %v, %v", acquired, err)
	}
	if err = second.Unlock(ctx); err != nil {
		t.Fatalf("second Unlock: %v", err)
	}
}

func TestUnlockRejectsPreviousOwnerAfterExpiry(t *testing.T) {
	client := newTestClient(t)
	ctx, cancel := testContext()
	defer cancel()

	key := testKey(t)
	defer func() { _, _ = client.Del(context.Background(), key) }()

	previous := NewWithClient(client, key, WithTTL(100*time.Millisecond), WithToken("owner-previous"))
	current := NewWithClient(client, key, WithToken("owner-current"))

	if acquired, err := previous.TryLock(ctx); err != nil || !acquired {
		t.Fatalf("previous TryLock = %v, %v", acquired, err)
	}
	time.Sleep(200 * time.Millisecond) // Let the lock expire.

	if acquired, err := current.TryLock(ctx); err != nil || !acquired {
		t.Fatalf("current TryLock = %v, %v", acquired, err)
	}
	if err := previous.Unlock(ctx); !errors.Is(err, ErrNotHeld) {
		t.Fatalf("previous Unlock = %v, want ErrNotHeld", err)
	}
	if locked, err := current.IsLocked(ctx); err != nil || !locked {
		t.Fatalf("current IsLocked = %v, %v, want true", locked, err)
	}
	if extended, err := current.Refresh(ctx); err != nil || !extended {
		t.Fatalf("current Refresh = %v, %v, want true", extended, err)
	}
	if err := current.Unlock(ctx); err != nil {
		t.Fatalf("current Unlock: %v", err)
	}
}

func TestRefreshExtendsTTL(t *testing.T) {
	client := newTestClient(t)
	ctx, cancel := testContext()
	defer cancel()

	lock := testLock(t, client, WithTTL(300*time.Millisecond))
	if acquired, err := lock.TryLock(ctx); err != nil || !acquired {
		t.Fatalf("TryLock = %v, %v", acquired, err)
	}

	time.Sleep(150 * time.Millisecond)
	if extended, err := lock.Refresh(ctx); err != nil || !extended {
		t.Fatalf("Refresh = %v, %v, want true", extended, err)
	}
	// Past the original deadline but inside the refreshed one.
	time.Sleep(200 * time.Millisecond)
	if locked, err := lock.IsLocked(ctx); err != nil || !locked {
		t.Fatalf("IsLocked after refresh = %v, %v, want true", locked, err)
	}
	if err := lock.Unlock(ctx); err != nil {
		t.Fatalf("Unlock: %v", err)
	}
}

func TestLockWaitsForRelease(t *testing.T) {
	client := newTestClient(t)
	ctx, cancel := testContext()
	defer cancel()

	holder := testLock(t, client)
	waiter := testLockOnSameKey(t, client, holder,
		WithWaitTimeout(2*time.Second),
		WithRetryInterval(20*time.Millisecond),
	)
	if acquired, err := holder.TryLock(ctx); err != nil || !acquired {
		t.Fatalf("holder TryLock = %v, %v", acquired, err)
	}

	released := make(chan struct{})
	go func() {
		time.Sleep(150 * time.Millisecond)
		_ = holder.Unlock(context.Background())
		close(released)
	}()

	start := time.Now()
	if err := waiter.Lock(ctx); err != nil {
		t.Fatalf("waiter Lock: %v", err)
	}
	if elapsed := time.Since(start); elapsed < 100*time.Millisecond {
		t.Fatalf("waiter acquired after %s, expected to wait for the release", elapsed)
	}
	if err := waiter.Unlock(ctx); err != nil {
		t.Fatalf("waiter Unlock: %v", err)
	}
	<-released
}

func TestLockTimesOut(t *testing.T) {
	client := newTestClient(t)
	ctx, cancel := testContext()
	defer cancel()

	holder := testLock(t, client)
	waiter := testLockOnSameKey(t, client, holder,
		WithWaitTimeout(150*time.Millisecond),
		WithRetryInterval(20*time.Millisecond),
	)
	if acquired, err := holder.TryLock(ctx); err != nil || !acquired {
		t.Fatalf("holder TryLock = %v, %v", acquired, err)
	}

	if err := waiter.Lock(ctx); !errors.Is(err, ErrNotAcquired) {
		t.Fatalf("waiter Lock = %v, want ErrNotAcquired", err)
	}
	if err := holder.Unlock(ctx); err != nil {
		t.Fatalf("holder Unlock: %v", err)
	}
}

func TestLockStopsOnContextDone(t *testing.T) {
	client := newTestClient(t)
	ctx, cancel := testContext()
	defer cancel()

	holder := testLock(t, client)
	waiter := testLockOnSameKey(t, client, holder,
		WithWaitTimeout(0), // Wait until the context is done.
		WithRetryInterval(20*time.Millisecond),
	)
	if acquired, err := holder.TryLock(ctx); err != nil || !acquired {
		t.Fatalf("holder TryLock = %v, %v", acquired, err)
	}

	waitCtx, waitCancel := context.WithTimeout(ctx, 100*time.Millisecond)
	defer waitCancel()
	if err := waiter.Lock(waitCtx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("waiter Lock = %v, want context.DeadlineExceeded", err)
	}
	if err := holder.Unlock(ctx); err != nil {
		t.Fatalf("holder Unlock: %v", err)
	}
}

func TestDoReleasesLock(t *testing.T) {
	client := newTestClient(t)
	ctx, cancel := testContext()
	defer cancel()

	lock := testLock(t, client)
	err := lock.Do(ctx, func(ctx context.Context) error {
		locked, err := lock.IsLocked(ctx)
		if err != nil {
			return err
		}
		if !locked {
			return errors.New("lock is not held inside Do")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("Do: %v", err)
	}
	if locked, err := lock.IsLocked(ctx); err != nil || locked {
		t.Fatalf("IsLocked after Do = %v, %v, want false", locked, err)
	}

	wantErr := errors.New("callback failed")
	if err := lock.Do(ctx, func(context.Context) error { return wantErr }); !errors.Is(err, wantErr) {
		t.Fatalf("Do error = %v, want %v", err, wantErr)
	}
	if locked, err := lock.IsLocked(ctx); err != nil || locked {
		t.Fatalf("IsLocked after failed Do = %v, %v, want false", locked, err)
	}
}

func TestUnlockWithoutAcquire(t *testing.T) {
	client := newTestClient(t)
	ctx, cancel := testContext()
	defer cancel()

	lock := testLock(t, client)
	if err := lock.Unlock(ctx); !errors.Is(err, ErrNotHeld) {
		t.Fatalf("Unlock = %v, want ErrNotHeld", err)
	}
	if _, err := lock.Refresh(ctx); !errors.Is(err, ErrNotHeld) {
		t.Fatalf("Refresh = %v, want ErrNotHeld", err)
	}
}

func TestEmptyKeyIsRejected(t *testing.T) {
	client := newTestClient(t)
	ctx, cancel := testContext()
	defer cancel()

	if _, err := NewWithClient(client, "").TryLock(ctx); err == nil {
		t.Fatal("TryLock with an empty key succeeded")
	}
	if err := NewWithClient(nil, "key").Lock(ctx); err == nil {
		t.Fatal("Lock with a nil client succeeded")
	}
}

func TestConcurrentTryLockHasOneWinner(t *testing.T) {
	client := newTestClient(t)
	ctx, cancel := testContext()
	defer cancel()

	key := testKey(t)
	defer func() { _, _ = client.Del(context.Background(), key) }()

	const contenders = 8
	var (
		wg       sync.WaitGroup
		winners  atomic.Int32
		winnerMu sync.Mutex
		winner   *Lock
	)
	for range contenders {
		wg.Add(1)
		go func() {
			defer wg.Done()
			lock := NewWithClient(client, key)
			acquired, err := lock.TryLock(ctx)
			if err != nil {
				t.Errorf("TryLock: %v", err)
				return
			}
			if acquired {
				winners.Add(1)
				winnerMu.Lock()
				winner = lock
				winnerMu.Unlock()
			}
		}()
	}
	wg.Wait()

	if got := winners.Load(); got != 1 {
		t.Fatalf("%d contenders acquired the lock, want exactly 1", got)
	}
	winnerMu.Lock()
	held := winner
	winnerMu.Unlock()
	if held != nil {
		if err := held.Unlock(ctx); err != nil {
			t.Fatalf("winner Unlock: %v", err)
		}
	}
}

// testKey returns a unique key and removes it when the test ends.
func testKey(t *testing.T) string {
	t.Helper()
	return fmt.Sprintf("gf-template:lock:test:%s:%d", t.Name(), time.Now().UnixNano())
}

// testLockOnSameKey builds a second lock on the same key as base, with the
// same test cleanup.
func testLockOnSameKey(t *testing.T, client *gredis.Redis, base *Lock, opts ...Option) *Lock {
	t.Helper()
	t.Cleanup(func() {
		_, _ = client.Del(context.Background(), base.Key())
	})
	return NewWithClient(client, base.Key(), opts...)
}

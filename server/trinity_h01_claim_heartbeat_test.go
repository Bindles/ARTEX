package server

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Autumn-27/artex/agent"
	"github.com/Autumn-27/artex/db"
)

type unreachableDB struct{ attempts *atomic.Int64 }

func (u unreachableDB) Connect(context.Context) (driver.Conn, error) {
	u.attempts.Add(1)
	return nil, errors.New("dial tcp: connection refused")
}
func (u unreachableDB) Driver() driver.Driver { return nil }

func TestTrinityH01_WorkerStopsWhenClaimCannotBeRenewed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var attempts atomic.Int64
		sqlDB := sql.OpenDB(unreachableDB{&attempts})
		defer sqlDB.Close()
		store := (&db.DB{DB: sqlDB}).Exploration(1)

		ctx, cancel := context.WithCancelCause(context.Background())
		defer cancel(nil)
		stop := startClaimHeartbeat(store, db.IntentClaimHeartbeatInterval, "work#1", 1, "token-1", cancel)
		defer stop()

		time.Sleep(db.IntentClaimTTL + 2*db.IntentClaimHeartbeatInterval)
		synctest.Wait()

		if attempts.Load() == 0 {
			t.Fatal("no heartbeat was attempted: the test did not exercise the failure path")
		}
		if ctx.Err() == nil {
			t.Fatalf("worker still running %v after its last acknowledged heartbeat (%d failed heartbeats, claim TTL %v): the claim has expired and can be taken over, but this run was not cancelled",
				db.IntentClaimTTL+2*db.IntentClaimHeartbeatInterval, attempts.Load(), db.IntentClaimTTL)
		}
		if cause := context.Cause(ctx); !errors.Is(cause, agent.AbortWorkClaimLost) {
			t.Fatalf("cancel cause=%v, want AbortWorkClaimLost", cause)
		}
	})
}

func TestTrinityH01_WorkerStaysAliveUntilClaimExpiryWindow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var attempts atomic.Int64
		sqlDB := sql.OpenDB(unreachableDB{&attempts})
		defer sqlDB.Close()
		store := (&db.DB{DB: sqlDB}).Exploration(1)

		ctx, cancel := context.WithCancelCause(context.Background())
		defer cancel(nil)
		stop := startClaimHeartbeat(store, db.IntentClaimHeartbeatInterval, "work#1", 1, "token-1", cancel)
		defer stop()

		// Still inside the TTL-minus-one-interval window: failed heartbeats are
		// retried, and the worker has not yet assumed the claim is gone.
		time.Sleep(db.IntentClaimTTL - 2*db.IntentClaimHeartbeatInterval)
		synctest.Wait()
		if attempts.Load() == 0 {
			t.Fatal("no heartbeat was attempted before the expiry window")
		}
		if ctx.Err() != nil {
			t.Fatalf("worker cancelled too early after %v without an acknowledged heartbeat: %v",
				db.IntentClaimTTL-2*db.IntentClaimHeartbeatInterval, context.Cause(ctx))
		}

		// Past TTL-minus-one-interval it must assume the claim was lost.
		time.Sleep(2 * db.IntentClaimHeartbeatInterval)
		synctest.Wait()
		if cause := context.Cause(ctx); !errors.Is(cause, agent.AbortWorkClaimLost) {
			t.Fatalf("cancel cause=%v, want AbortWorkClaimLost", cause)
		}
	})
}

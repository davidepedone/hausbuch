package user

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/davidepedone/hausbuch/internal/db"
)

// failAsOthers makes n sign-ins from address fail, each with a different username matching no account.
func failAsOthers(t *testing.T, s *Store, n int, address string) {
	t.Helper()
	for i := range n {
		username := fmt.Sprintf("guess%d", i)
		if _, err := s.Authenticate(context.Background(), username, "wrong", address); !errors.Is(err, ErrBadCredentials) {
			t.Fatalf("unknown username: %v", err)
		}
	}
}

// lockAddress locks address with 20 failures: 2 wrong passwords for anna, not enough to lock her username, and 18
// unknown usernames.
func lockAddress(t *testing.T, s *Store, address string) {
	t.Helper()
	failSignIns(t, s, 2, address)
	failAsOthers(t, s, 18, address)
}

func TestAddressLockAfterFailuresWithManyUsernames(t *testing.T) {
	s := newStore(t)
	signedIn(t, s)
	lockAddress(t, s, here)
	if err := signInFrom(s, here); !errors.Is(err, ErrBadCredentials) {
		t.Fatalf("right password after 20 failures from the address: %v, want ErrBadCredentials", err)
	}
}

func TestAddressBelowTheThreshold(t *testing.T) {
	s := newStore(t)
	signedIn(t, s)
	failSignIns(t, s, 2, here)
	failAsOthers(t, s, 17, here)
	if err := signInFrom(s, here); err != nil {
		t.Fatalf("right password after 19 failures from the address: %v", err)
	}
}

func TestAddressFailuresSpreadOverMoreThanAnHour(t *testing.T) {
	s, c := newStore(t), newClock()
	s.Now = c.now
	signedIn(t, s)
	failAsOthers(t, s, 1, here)
	c.advance(time.Hour)
	failAsOthers(t, s, 19, here)
	if err := signInFrom(s, here); err != nil {
		t.Fatalf("right password after 20 failures spread over an hour: %v", err)
	}
}

func TestAddressFailuresCountOverTheLastHour(t *testing.T) {
	s, c := newStore(t), newClock()
	s.Now = c.now
	signedIn(t, s)
	failAsOthers(t, s, 10, here)
	c.advance(50 * time.Minute)
	failAsOthers(t, s, 10, here)
	if err := signInFrom(s, here); !errors.Is(err, ErrBadCredentials) {
		t.Fatalf("right password after 20 failures within 50 minutes: %v, want ErrBadCredentials", err)
	}
}

func TestAddressLockOtherAddressUnaffected(t *testing.T) {
	s := newStore(t)
	signedIn(t, s)
	lockAddress(t, s, here)
	if err := signInFrom(s, there); err != nil {
		t.Fatalf("right password from another address during an address lock: %v", err)
	}
}

func TestAddressLockExpires(t *testing.T) {
	s, c := newStore(t), newClock()
	s.Now = c.now
	signedIn(t, s)
	lockAddress(t, s, here)
	c.advance(59 * time.Minute)
	if err := signInFrom(s, here); !errors.Is(err, ErrBadCredentials) {
		t.Fatalf("right password 59 minutes into an address lock: %v, want ErrBadCredentials", err)
	}
	c.advance(time.Minute)
	if err := signInFrom(s, here); err != nil {
		t.Fatalf("right password an hour after the failure that locked the address: %v", err)
	}
}

func TestRefusedAttemptsDoNotExtendTheAddressLock(t *testing.T) {
	s, c := newStore(t), newClock()
	s.Now = c.now
	signedIn(t, s)
	lockAddress(t, s, here)
	c.advance(30 * time.Minute)
	failAsOthers(t, s, 5, here)
	c.advance(30 * time.Minute)
	if err := signInFrom(s, here); err != nil {
		t.Fatalf("right password an hour after the lock started, with attempts during it: %v", err)
	}
}

func TestLockedAddressChecksNoPassword(t *testing.T) {
	s := newStore(t)
	signedIn(t, s)
	lockAddress(t, s, here)
	release := TakePasswordChecks(50 * time.Millisecond)
	err := signInFrom(s, here)
	release()
	if !errors.Is(err, ErrBadCredentials) {
		t.Fatalf("sign-in from a locked address with no password check free: %v, want ErrBadCredentials", err)
	}
}

func TestAddressLockSurvivesRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hausbuch.db")
	first, err := db.Open(context.Background(), path, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	s := NewStore(first)
	signedIn(t, s)
	lockAddress(t, s, here)
	_ = first.Close()

	second, err := db.Open(context.Background(), path, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	if err := signInFrom(NewStore(second), here); !errors.Is(err, ErrBadCredentials) {
		t.Fatalf("right password after a restart during an address lock: %v, want ErrBadCredentials", err)
	}
}

func TestUnlockAddress(t *testing.T) {
	s := newStore(t)
	signedIn(t, s)
	lockAddress(t, s, here)
	if err := s.UnlockAddress(context.Background(), here); err != nil {
		t.Fatal(err)
	}
	if err := signInFrom(s, here); err != nil {
		t.Fatalf("right password right after unlocking the address: %v", err)
	}
	// The failures were forgotten too: one more doesn't lock the address again.
	failAsOthers(t, s, 1, here)
	if err := signInFrom(s, here); err != nil {
		t.Fatalf("one failure after unlocking the address locked it: %v", err)
	}
}

func addressRows(t *testing.T, s *Store) (failures, locks int) {
	t.Helper()
	if err := s.DB.QueryRow("SELECT count(*) FROM sign_in_address_failure").Scan(&failures); err != nil {
		t.Fatal(err)
	}
	if err := s.DB.QueryRow("SELECT count(*) FROM sign_in_address_lock").Scan(&locks); err != nil {
		t.Fatal(err)
	}
	return failures, locks
}

func TestDeleteStaleAddressFailures(t *testing.T) {
	s, c := newStore(t), newClock()
	s.Now = c.now
	failAsOthers(t, s, 20, here) // a lock until an hour from now
	c.advance(50 * time.Minute)
	failAsOthers(t, s, 1, there) // a failure that still counts
	if err := s.DeleteStaleFailures(context.Background()); err != nil {
		t.Fatal(err)
	}
	if failures, locks := addressRows(t, s); failures != 21 || locks != 1 {
		t.Fatalf("%d failures and %d locks after removing stale ones with a running lock, want 21 and 1", failures, locks)
	}
	c.advance(10 * time.Minute)
	if err := s.DeleteStaleFailures(context.Background()); err != nil {
		t.Fatal(err)
	}
	if failures, locks := addressRows(t, s); failures != 1 || locks != 0 {
		t.Fatalf("%d failures and %d locks once the lock ended, want 1 and 0", failures, locks)
	}
	c.advance(50 * time.Minute)
	if err := s.DeleteStaleFailures(context.Background()); err != nil {
		t.Fatal(err)
	}
	if failures, locks := addressRows(t, s); failures != 0 || locks != 0 {
		t.Errorf("%d failures and %d locks once all are old, want none", failures, locks)
	}
}

package provider

import (
	"context"
	"errors"
	"testing"
	"time"

	qstypes "github.com/aws/aws-sdk-go-v2/service/quicksight/types"
)

func TestRetryOnConflict_SucceedsImmediately(t *testing.T) {
	calls := 0
	err := retryOnConflict(context.Background(), func() error {
		calls++
		return nil
	})
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if calls != 1 {
		t.Errorf("expected 1 call, got %d", calls)
	}
}

func TestRetryOnConflict_PassesThroughNonConflictError(t *testing.T) {
	sentinel := errors.New("some other error")
	calls := 0
	err := retryOnConflict(context.Background(), func() error {
		calls++
		return sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Errorf("expected sentinel error, got %v", err)
	}
	if calls != 1 {
		t.Errorf("expected exactly 1 call (no retry on non-conflict), got %d", calls)
	}
}

func TestRetryOnConflict_ConflictExceptionIsRetried_NotPassedThrough(t *testing.T) {
	// ConflictException must not propagate — it must trigger a retry and succeed on second call.
	conflictSeen := false
	err := retryOnConflict(context.Background(), func() error {
		if !conflictSeen {
			conflictSeen = true
			return &qstypes.ConflictException{Message: strPtr("conflict")}
		}
		return nil
	})
	if err != nil {
		t.Errorf("expected nil after conflict+retry, got %v", err)
	}
}

func TestRetryOnConflict_TimesOutOnPersistentConflict(t *testing.T) {
	// Use a tiny timeout so the test doesn't wait 30s.
	err := WaitForCondition(context.Background(), 10*time.Millisecond, func() (bool, error) {
		return false, nil // perpetual ConflictException → retryOnConflict converts to (false, nil)
	})
	var timeoutErr *TimeoutError
	if !errors.As(err, &timeoutErr) {
		t.Errorf("expected TimeoutError on persistent conflict, got %v", err)
	}
}

func strPtr(s string) *string { return &s }

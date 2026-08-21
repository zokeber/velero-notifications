package notifications

import (
	"errors"
	"strings"
	"testing"
)

type stubNotifier struct {
	err error
}

func (s *stubNotifier) Notify(_, _ string) error {
	return s.err
}

func TestMultiNotifierNotifyAggregatesErrors(t *testing.T) {
	t.Parallel()

	multi := NewMultiNotifier(
		&stubNotifier{},
		&stubNotifier{err: errors.New("slack error")},
		&stubNotifier{err: errors.New("telegram error")},
	)

	err := multi.Notify("Failed", "backup failed")
	if err == nil {
		t.Fatal("expected aggregated error")
	}

	if !strings.Contains(err.Error(), "slack error") || !strings.Contains(err.Error(), "telegram error") {
		t.Fatalf("expected joined error to contain child errors, got %q", err.Error())
	}
}

func TestMultiNotifierAddIgnoresNil(t *testing.T) {
	t.Parallel()

	multi := NewMultiNotifier(nil)
	if err := multi.Notify("Completed", "backup completed"); err != nil {
		t.Fatalf("expected no error with empty notifier list, got %v", err)
	}
}

package natsx

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

func TestTransientStartError(t *testing.T) {
	for _, err := range []error{jetstream.ErrStreamNotFound, nats.ErrNoResponders, nats.ErrTimeout, context.DeadlineExceeded, fmt.Errorf("wrap: %w", jetstream.ErrStreamNotFound)} {
		if !TransientStartError(err) {
			t.Fatalf("%v should be transient", err)
		}
	}
	if TransientStartError(errors.New("permissions violation")) {
		t.Fatal("a permission error is not transient")
	}
}

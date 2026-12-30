//go:build js && wasm

// Package bindingerr provides the error returned when a binding call is
// rejected with a numeric "code" property.
package bindingerr

import (
	"context"
	"syscall/js"

	"github.com/syumai/workers-go/exp/internal/bindingerr"
)

// Error is a rejection that has a numeric "code" property.
type Error = bindingerr.Error

func Await(promise js.Value) (js.Value, error) { return bindingerr.Await(promise) }

func AwaitContext(ctx context.Context, promise js.Value) (js.Value, error) {
	return bindingerr.AwaitContext(ctx, promise)
}

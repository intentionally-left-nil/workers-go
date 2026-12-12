//go:build js && wasm

package bindingerr

import (
	"context"
	"syscall/js"

	"github.com/syumai/workers-go/internal/jsutil"
)

// Error is a rejection that has a numeric "code" property.
type Error struct {
	Reason string
	Code   int
}

func (e *Error) Error() string { return "failed on promise: " + e.Reason }

func Mapper(reason js.Value) error {
	if reason.Type() != js.TypeObject {
		return nil
	}
	code := reason.Get("code")
	if code.Type() != js.TypeNumber {
		return nil
	}
	return &Error{Reason: jsutil.ErrorString(reason), Code: code.Int()}
}

func Await(promise js.Value) (js.Value, error) {
	return jsutil.AwaitPromiseWith(promise, Mapper)
}

func AwaitContext(ctx context.Context, promise js.Value) (js.Value, error) {
	return jsutil.AwaitPromiseContextWith(ctx, promise, Mapper)
}

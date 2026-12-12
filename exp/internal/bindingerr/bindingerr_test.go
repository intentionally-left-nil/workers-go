//go:build js && wasm

package bindingerr

import (
	"context"
	"errors"
	"fmt"
	"syscall/js"
	"testing"
)

func rejected(expr string) js.Value {
	return js.Global().Get("Function").New("return Promise.reject(" + expr + ")").Invoke()
}

func TestAwait(t *testing.T) {
	tests := []struct {
		name     string
		expr     string
		wantCode int
		wantErr  bool
	}{
		{"a rejection with a code", `Object.assign(new Error("x"), {code: 1234})`, 1234, true},
		{"a code of 0 is still a code", `Object.assign(new Error("x"), {code: 0})`, 0, true},
		{"a rejection with no code", `new Error("x")`, 0, false},
		{"a string code", `Object.assign(new Error("x"), {code: "ECONNRESET"})`, 0, false},
		{"a primitive", `"just text"`, 0, false},
		{"null", `null`, 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Await(rejected(tt.expr))
			err = fmt.Errorf("wrapped: %w", err)

			var be *Error
			if got := errors.As(err, &be); got != tt.wantErr {
				t.Fatalf("errors.As(*Error) = %v, want %v (err = %v)", got, tt.wantErr, err)
			}
			if tt.wantErr && be.Code != tt.wantCode {
				t.Errorf("Code = %d, want %d", be.Code, tt.wantCode)
			}
		})
	}
}

func TestErrorMessage(t *testing.T) {
	_, withCode := Await(rejected(`Object.assign(new Error("failed"), {code: 1234})`))
	_, without := Await(rejected(`new Error("failed")`))
	if withCode.Error() != without.Error() || withCode.Error() != "failed on promise: Error: failed" {
		t.Errorf("messages differ: %q vs %q", withCode, without)
	}
}

func TestAwaitContext(t *testing.T) {
	_, err := AwaitContext(context.Background(), rejected(`Object.assign(new Error("x"), {code: 1})`))
	var be *Error
	if !errors.As(err, &be) || be.Code != 1 {
		t.Fatalf("err = %v (%T), want *Error with code 1", err, err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	never := js.Global().Get("Promise").New(js.FuncOf(func(js.Value, []js.Value) any { return nil }))
	if _, err := AwaitContext(ctx, never); !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want context.Canceled", err)
	}
}

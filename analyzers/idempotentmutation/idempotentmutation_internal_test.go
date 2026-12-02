package idempotentmutation

import "testing"

func TestModulePackageMatchesMajorVersionRoots(t *testing.T) {
	t.Parallel()

	cases := map[string]bool{
		"github.com/faustbrian/go-jsonrpc":             true,
		"github.com/faustbrian/go-jsonrpc/v2":          true,
		"github.com/faustbrian/go-jsonrpc/v10":         true,
		"github.com/faustbrian/go-jsonrpc/v1":          false,
		"github.com/faustbrian/go-jsonrpc/v0":          false,
		"github.com/faustbrian/go-jsonrpc/v":           false,
		"github.com/faustbrian/go-jsonrpc/v2x":         false,
		"github.com/faustbrian/go-jsonrpc/v2/sub":      false,
		"github.com/faustbrian/go-jsonrpc/interop":     false,
		"github.com/faustbrian/go-jsonrpcx":            false,
		"example.com/github.com/faustbrian/go-jsonrpc": false,
	}
	for path, want := range cases {
		if got := modulePackage(path, jsonrpcModule); got != want {
			t.Errorf("modulePackage(%q) = %t, want %t", path, got, want)
		}
	}
}

func TestMutatingPatternReadsMethodToken(t *testing.T) {
	t.Parallel()

	cases := map[string]bool{
		"POST /orders":             true,
		"  PUT\t/orders/{id}":      true,
		"PATCH example.com/orders": true,
		"DELETE /orders/{id}":      true,
		"GET /orders":              false,
		"/orders":                  false,
		"POST":                     false,
		"post /orders":             false,
		"":                         false,
		"OPTIONS /orders":          false,
	}
	for pattern, want := range cases {
		if got := mutatingPattern(pattern); got != want {
			t.Errorf("mutatingPattern(%q) = %t, want %t", pattern, got, want)
		}
	}
}

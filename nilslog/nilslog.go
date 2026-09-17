// Package nilslog creates a [slog.Logger] that does nothing.
//
// Deprecated: use slog.New(slog.DiscardHandler). See [New] and [NewIfNil].
package nilslog

import (
	"log/slog"
)

// New returns a *slog.Logger that does nothing, using [slog.DiscardHandler].
//
// The standard library slog package was introduced in Go 1.21 (2023-08), and DiscardHandler was
// not added until Go 1.24 (2025-02). Now that is exists, this function is deprecated.
//
// Deprecated: use slog.New(slog.DiscardHandler).
func New() *slog.Logger {
	return slog.New(slog.DiscardHandler)
}

// NewIfNil returns logger if it is not nil, or [New] if it is nil. Now that Go 1.24 includes
// [slog.DiscardHandler], callers should inline this function and remove the dependency.
//
// Deprecated: Inline this function.
func NewIfNil(logger *slog.Logger) *slog.Logger {
	if logger != nil {
		return logger
	}
	return slog.New(slog.DiscardHandler)
}

// Package services defines the contract every data source implements.
// System (gopsutil) services live in services/system; future HTTP-based
// services (weather, crypto, ...) get sibling packages and implement the
// same interface.
package services

import (
	"context"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type Service interface {
	// Name identifies the service; it matches the widget/config key.
	Name() string
	// Fetch gathers data and returns it as a tea.Msg. It runs off the
	// Update loop and must respect ctx cancellation. Errors are carried
	// inside the returned Msg, never as a panic or crash.
	Fetch(ctx context.Context) tea.Msg
	// Interval is how often the service should be polled.
	Interval() time.Duration
}

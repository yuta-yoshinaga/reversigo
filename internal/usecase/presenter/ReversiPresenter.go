// Package presenter defines the response formatting contract for use cases.
package presenter

import "github.com/yuta-yoshinaga/reversigo/internal/domain"

// ReversiPresenter converts domain events into the application response.
type ReversiPresenter interface {
	// Output formats a successful operation and its events.
	Output(events []domain.ReversiEvent) string
	// OutputUnknown formats an unknown command response.
	OutputUnknown() string
}

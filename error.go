package trenova

import "fmt"

// Error carries the HTTP status and the server's problem document.
type Error struct {
	Status  int
	Problem Problem
}

func (e *Error) Error() string {
	return fmt.Sprintf("trenova: HTTP %d: %v", e.Status, e.Problem.Title())
}

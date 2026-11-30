package model

import "fmt"

// Priority is a plain 0-3 scale; see the README for what each value means.
type Priority uint8

const (
	MinPriority Priority = 0
	MaxPriority Priority = 3
)

func (p Priority) Validate() error {
	if p < MinPriority || p > MaxPriority {
		return fmt.Errorf("priority must be between %d and %d, got %d", MinPriority, MaxPriority, p)
	}
	return nil
}

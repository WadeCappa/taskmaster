package model

import "fmt"

// Priority is a plain 0-3 scale; see the README for what each value means.
type Priority uint8

const (
	MinPriority     Priority = 0
	MaxPriority     Priority = 3
	DefaultPriority Priority = 2
)

func ParsePriority(raw uint32) (Priority, error) {
	if raw > uint32(MaxPriority) {
		return 0, fmt.Errorf("priority must be between %d and %d, got %d", MinPriority, MaxPriority, raw)
	}
	return Priority(raw), nil
}

func (p Priority) Validate() error {
	if p < MinPriority || p > MaxPriority {
		return fmt.Errorf("priority must be between %d and %d, got %d", MinPriority, MaxPriority, p)
	}
	return nil
}

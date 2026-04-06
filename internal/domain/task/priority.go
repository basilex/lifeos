package task

import "fmt"

type Priority string

const (
	Low      Priority = "low"
	Medium   Priority = "medium"
	High     Priority = "high"
	Critical Priority = "critical"
)

func NewPriority(p string) (Priority, error) {
	switch Priority(p) {
	case Low, Medium, High, Critical:
		return Priority(p), nil
	default:
		return "", fmt.Errorf("invalid priority: %s", p)
	}
}

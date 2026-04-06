package task

import "fmt"

type Status string

const (
	Backlog    Status = "backlog"
	InProgress Status = "in_progress"
	Done       Status = "done"
	Cancelled  Status = "cancelled"
)

func NewStatus(s string) (Status, error) {
	switch Status(s) {
	case Backlog, InProgress, Done, Cancelled:
		return Status(s), nil
	default:
		return "", fmt.Errorf("invalid status: %s", s)
	}
}

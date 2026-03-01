package modals

import(
	"time"
)


type TaskStatus int

const (
	Pending TaskStatus = iota
	InProgress
	Completed
)

type Task struct {
	ID        string
	Title     string
	CreatedAt time.Time
	Deadline  time.Time
	Status    TaskStatus
}

func (s TaskStatus) String() string {
	switch s {
	case Pending:
		return "Pending"
	case InProgress:
		return "InProgress"
	case Completed:
		return "Completed"
	default:
		return "Unknown"
	}
}
package domain

import (
	"time"
)

type TaskStatus string

const (
	OPEN        TaskStatus = "open"
	IN_PROGRESS TaskStatus = "in_progress"
	REVIEW      TaskStatus = "review"
	TESTING     TaskStatus = "testing"
	TESTED      TaskStatus = "tested"
	DONE        TaskStatus = "done"
)

type Task struct {
	Title       string
	Description *string
	Status      TaskStatus
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

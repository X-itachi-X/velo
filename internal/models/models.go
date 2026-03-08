package models

import "time"

type TaskStatus string

const (
	StatusTodo       TaskStatus = "TODO"
	StatusInProgress TaskStatus = "IN_PROGRESS"
	StatusDone       TaskStatus = "DONE"
	StatusBlocked    TaskStatus = "BLOCKED"
)

type TaskType string

const (
	TypeFeat TaskType = "feat"
	TypeBug  TaskType = "bug"
)

type Task struct {
	ID            string     `json:"id"`
	Description   string     `json:"description"`
	Type          TaskType   `json:"type"`
	EstimatedTime float64    `json:"estimated_time"` // in hours
	Status        TaskStatus `json:"status"`
	ActualTime    float64    `json:"actual_time"` // in hours
}

type State struct {
	ActiveTaskID    string    `json:"active_task_id"`
	StartTime       time.Time `json:"start_time"`
	AccumulatedTime float64   `json:"accumulated_time"` // in hours
}

package entity

import "time"

type Task struct {
	ID          string     `json:"id"`
	Number      string     `json:"number"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Status      TaskStatus `json:"status"`
	AuthorID    string     `json:"authorId"`
	AssigneeID  *string    `json:"assigneeId"`
	ProjectID   string     `json:"projectId"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
}

type TaskFilter struct {
	ProjectID *string
	Status    *TaskStatus
	Page      int
	Limit     int
}

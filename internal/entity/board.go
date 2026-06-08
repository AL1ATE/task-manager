package entity

type Board struct {
	ProjectID string                `json:"projectId"`
	Columns   map[TaskStatus][]Task `json:"columns"`
}

package dto

import "taskmanager/internal/entity"

func ToTaskResponse(t entity.Task) TaskResponse {
	return TaskResponse{
		ID:          t.ID,
		Number:      t.Number,
		Title:       t.Title,
		Description: t.Description,
		Status:      string(t.Status),
		AuthorID:    t.AuthorID,
		AssigneeID:  t.AssigneeID,
		ProjectID:   t.ProjectID,
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
	}
}

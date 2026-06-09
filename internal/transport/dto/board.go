package dto

type BoardResponse struct {
	ProjectID string                    `json:"projectId"`
	Columns   map[string][]TaskResponse `json:"columns"`
}

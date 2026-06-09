package dto

type UserResponse struct {
	ID    string `json:"id"`
	Login string `json:"login"`
}

type RegisterRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

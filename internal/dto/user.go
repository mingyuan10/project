package dto

import "time"

type CreateUserReq struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type UpdateUserReq struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type UserResp struct {
	ID        uint      `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type PaginationReq struct {
	Offset int `json:"offset"`
	Limit  int `json:"limit"`
}

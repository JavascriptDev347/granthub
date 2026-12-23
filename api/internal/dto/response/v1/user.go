package v1

import (
	"time"

	"github.com/JavascriptDev347/granthub.git/internal/domain"
	"github.com/google/uuid"
)

// UserResponse UserResponse'da password_hash yo'q: domain.User'ni to'g'ridan-to'g'ri
// JSON qilib yubormaymiz.
type UserResponse struct {
	ID        uuid.UUID         `json:"id" swaggertype:"string" format:"uuid"`
	Email     string            `json:"email" example:"ali@gmail.com"`
	FullName  string            `json:"full_name" example:"Ali Valiyev"`
	Language  string            `json:"language" example:"uz"`
	Status    domain.UserStatus `json:"status"`
	CreatedAt time.Time         `json:"created_at"`
}

func NewUserListResponse(users []domain.User) []UserResponse {
	items := make([]UserResponse, 0, len(users))
	for i := range users {
		items = append(items, NewUserResponse(&users[i]))
	}
	return items
}

func NewUserResponse(user *domain.User) UserResponse {
	return UserResponse{
		ID:        user.ID,
		Email:     user.Email,
		FullName:  user.FullName,
		Language:  user.Language,
		Status:    user.Status,
		CreatedAt: user.CreatedAt,
	}
}

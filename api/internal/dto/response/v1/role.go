package v1

import "github.com/JavascriptDev347/granthub.git/internal/domain"

type RoleResponse struct {
	ID    int64             `json:"id" example:"4"`
	Name  string            `json:"name" example:"admin"`
	Title map[string]string `json:"title"`
}

func NewRoleListResponse(roles []domain.Role) []RoleResponse {
	items := make([]RoleResponse, 0, len(roles))
	for _, role := range roles {
		items = append(items, RoleResponse{ID: role.ID, Name: role.Name, Title: role.Title})
	}
	return items
}

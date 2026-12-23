package request

import "strings"

type AssignRoleRequest struct {
	RoleName string `json:"role_name" validate:"required,max=50" example:"admin"`
}

func (r *AssignRoleRequest) Normalize() {
	r.RoleName = strings.TrimSpace(r.RoleName)
}

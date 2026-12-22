package request

import "strings"

type CreateUserRequest struct {
	Email    string `json:"email" validate:"required,email,max=254" example:"ali@gmail.com"`
	Password string `json:"password" validate:"required,min=8,max=128" example:"parol12345"`
	FullName string `json:"full_name" validate:"required,max=150" example:"Ali Valiyev"`
}

type ActivateUserRequest struct {
	Email string `json:"email" validate:"required,email" example:"ali@gmail.com"`
	Otp   string `json:"otp" validate:"required,len=6" example:"123456"`
}

type ResendOtpRequest struct {
	Email string `json:"email" validate:"required,email" example:"ali@gmail.com"`
}

func (r *CreateUserRequest) Normalize() {
	r.Email = normalizeEmail(r.Email)
	r.FullName = strings.TrimSpace(r.FullName)
}

func (r *ActivateUserRequest) Normalize() {
	r.Email = normalizeEmail(r.Email)
	r.Otp = strings.TrimSpace(r.Otp)
}

func (r *ResendOtpRequest) Normalize() {
	r.Email = normalizeEmail(r.Email)
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

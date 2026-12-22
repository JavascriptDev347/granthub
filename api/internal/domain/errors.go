package domain

import "errors"

// Xato turlari. Handler qatlami ularni HTTP kodga aylantiradi,
// domain HTTP haqida hech narsa bilmaydi.
var (
	ErrValidation   = errors.New("validation failed")
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
	ErrNotFound     = errors.New("not found")
	ErrConflict     = errors.New("conflict")
)

// Error foydalanuvchiga ko'rsatiladigan aniq xato.
// Code hamma tilda bir xil va tarjima faylidagi kalit ham shu.
type Error struct {
	Kind   error
	Code   string
	Fields []FieldError
}

// FieldError bitta maydondagi xato. Matn emas, qoida saqlanadi:
// tarjima javob yozilayotganda qilinadi.
type FieldError struct {
	Field string
	Rule  string
	Param string
}

// NewError masalan: NewError(ErrNotFound, "USER_NOT_FOUND").
func NewError(kind error, code string) *Error {
	return &Error{Kind: kind, Code: code}
}

func (e *Error) Error() string { return e.Code }

// Unwrap errors.Is(err, ErrNotFound) ishlashi uchun.
func (e *Error) Unwrap() error { return e.Kind }

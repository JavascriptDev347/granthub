package domain

const (
	RoleApplicant  = "applicant"
	RoleCommission = "commission"
	RoleChairman   = "chairman"
	RoleAdmin      = "admin"
)

type Role struct {
	ID          int64           `db:"id"`
	Name        string          `db:"name"`
	Title       LocalizedString `db:"title"`
	Description LocalizedString `db:"description"`
	Permissions []Permission    `db:"-"`
}

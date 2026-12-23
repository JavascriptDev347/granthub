package domain

type Permission struct {
	ID       int64  `db:"id"`
	Resource string `db:"resource"`
	Action   string `db:"action"`
}

// String "reviews.vote" ko'rinishini qaytaradi.
func (p Permission) String() string {
	return p.Resource + "." + p.Action
}

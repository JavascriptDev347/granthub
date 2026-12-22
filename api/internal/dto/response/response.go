package response

// Success barcha muvaffaqiyatli javoblarning yagona ko'rinishi.
type Success struct {
	Data any   `json:"data"`
	Meta *Meta `json:"meta,omitempty"`
}

// Meta ro'yxatlar uchun sahifalash ma'lumoti.
type Meta struct {
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
	Total    int64 `json:"total"`
}

// Failure barcha xato javoblarining yagona ko'rinishi.
type Failure struct {
	Error     Error  `json:"error"`
	RequestID string `json:"request_id"`
}

type Error struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields"`
}

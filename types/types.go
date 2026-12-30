package types

type User struct {
	Username string
	UserID   int
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type RegisterRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type ServerResponse struct {
	JWT string `json:"jwt"`
}

package user

type UserUpdateRequest struct {
	Id       int               `json:"id"`
	Nip      string            `json:"nip"`
	Email    string            `json:"email"`
	Password string            `json:"password"`
	IsActive bool              `json:"is_active"`
	Role     []UserRoleRequest `json:"role"`
}

type UserUpdatePasswordRequest struct {
	Id       int    `json:"id"`
	Password string `json:"password"`
}

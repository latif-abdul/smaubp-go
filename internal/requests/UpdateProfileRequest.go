package requests

type UpdateProfileRequest struct {
	Name  string `json:"name"`
	Email string `json:"email" binding:"required,email"`
}

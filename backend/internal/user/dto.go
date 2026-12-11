package user

// --- requests ---

type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// --- responses ---

type UserResponse struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
}

type MeResponse struct {
	UserResponse
	Roles []string `json:"roles"`
}

// --- mappers ---

func toUserResponse(u User) UserResponse {
	return UserResponse{
		ID:    u.ID,
		Email: u.Email,
	}
}

// map the user response with the roles
func toMeResponse(u User) MeResponse {
	roles := make([]string, 0, len(u.Roles))
	for _, r := range u.Roles {
		roles = append(roles, r.Name)
	}

	return MeResponse{
		UserResponse: toUserResponse(u),
		Roles:        roles,
	}
}

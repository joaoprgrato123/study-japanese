package user

import (
	"time"

	"github.com/joaoprgrato123/study-japanese/internal/role"
)

type User struct {
	ID        int64
	Email     string
	Password  string
	CreatedAt time.Time
	Roles     []role.Role
}

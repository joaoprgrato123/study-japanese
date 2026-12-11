package user

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/joaoprgrato123/study-japanese/internal/role"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrEmailTaken         = errors.New("email already in use")
	ErrInvalidInput       = errors.New("invalid input")
)

type UserService interface {
	Register(ctx context.Context, email, password string) (User, error)
	Login(ctx context.Context, email, password string) (User, error)
	GetByID(ctx context.Context, id int64) (User, error)
}

type userService struct {
	repo  UserRepository
	roles role.RoleService
}

func NewUserService(repo UserRepository, roles role.RoleService) UserService {
	return &userService{
		repo:  repo,
		roles: roles,
	}
}

func (s *userService) Register(ctx context.Context, email, password string) (User, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" || password == "" {
		return User{}, ErrInvalidInput
	}
	if len(password) < 8 {
		return User{}, fmt.Errorf("%w: password must be at least 8 characters", ErrInvalidInput)
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return User{}, fmt.Errorf("hashing password: %w", err)
	}

	u, err := s.repo.Create(ctx, email, string(hashed))
	if err != nil {
		if strings.Contains(err.Error(), "unique") {
			return User{}, ErrEmailTaken
		}
		return User{}, fmt.Errorf("creating user: %w", err)
	}

	return u, nil
}

func (s *userService) Login(ctx context.Context, email, password string) (User, error) {
	email = strings.TrimSpace(strings.ToLower(email))

	u, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		// don't reveal whether the email exists or not
		// always return the same error regardless
		return User{}, ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)); err != nil {
		return User{}, ErrInvalidCredentials
	}

	return u, nil
}

func (s *userService) GetByID(ctx context.Context, id int64) (User, error) {

	// get user details
	u, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return User{}, fmt.Errorf("getting user %d: %w", id, err)
	}

	// get user roles
	roles, err := s.roles.GetUserRoles(ctx, id)
	if err != nil {
		return User{}, fmt.Errorf("getting roles for user %d: %w", id, err)
	}

	// append the roles to the user struct
	u.Roles = roles
	return u, nil

}

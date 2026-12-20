package application

import (
	"context"
	"fmt"

	"shop/platform/fault"
	"shop/services/identity/internal/domain"
)

type UserRepository interface {
	Create(context.Context, *domain.User) error
	ByEmail(context.Context, domain.Email) (*domain.User, error)
}
type PasswordHasher interface {
	Hash(string) (string, error)
	Matches(string, string) bool
}
type TokenIssuer interface{ Issue(string) string }
type Service struct {
	repo     UserRepository
	password PasswordHasher
	tokens   TokenIssuer
	ids      func() string
}

func New(repo UserRepository, p PasswordHasher, t TokenIssuer, ids func() string) *Service {
	return &Service{repo, p, t, ids}
}

type Credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
type Result struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`
	Token  string `json:"token"`
}

func (s *Service) Register(ctx context.Context, in Credentials) (Result, error) {
	email, e := domain.NewEmail(in.Email)
	if e != nil || len(in.Password) < 8 || len(in.Password) > 72 {
		return Result{}, fmt.Errorf("%w: email or password (8-72 bytes)", fault.Invalid)
	}
	hash, e := s.password.Hash(in.Password)
	if e != nil {
		return Result{}, e
	}
	u, e := domain.NewUser(s.ids(), email, hash)
	if e != nil {
		return Result{}, e
	}
	if e = s.repo.Create(ctx, u); e != nil {
		return Result{}, e
	}
	return s.result(u), nil
}
func (s *Service) Login(ctx context.Context, in Credentials) (Result, error) {
	email, e := domain.NewEmail(in.Email)
	if e != nil || len(in.Password) > 72 {
		return Result{}, fault.Unauthorized
	}
	u, e := s.repo.ByEmail(ctx, email)
	if e != nil {
		if e == fault.NotFound {
			return Result{}, fault.Unauthorized
		}
		return Result{}, e
	}
	if u.CanLogin() != nil || !s.password.Matches(u.Hash(), in.Password) {
		return Result{}, fault.Unauthorized
	}
	return s.result(u), nil
}
func (s *Service) result(u *domain.User) Result {
	return Result{u.ID(), u.Email().String(), s.tokens.Issue(u.ID())}
}

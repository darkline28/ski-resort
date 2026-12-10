package auth

import (
	"context"
	"errors"
	"net/mail"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/darkline28/ski-resort/backend/internal/users"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

type UserRepository interface {
	Create(ctx context.Context, user users.User) (int, error)
	GetByEmail(ctx context.Context, email string) (users.User, error)
	GetByID(ctx context.Context, id int) (users.User, error)
	UpdateProfile(ctx context.Context, id int, name, email, phone *string) (users.User, error)
	GetPasswordHash(ctx context.Context, id int) (string, error)
	UpdatePasswordHash(ctx context.Context, id int, oldHash, newHash string) (bool, error)
}

type Service struct {
	repo      UserRepository
	jwtSecret []byte
	tokenTTL  time.Duration
}

type Claims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

func NewService(repo UserRepository, jwtSecret []byte, tokenTTL time.Duration) *Service {
	return &Service{repo: repo, jwtSecret: jwtSecret, tokenTTL: tokenTTL}
}

func (s *Service) generateToken(id int, role string) (string, error) {
	now := time.Now()
	claims := Claims{
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.Itoa(id),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.tokenTTL))},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.jwtSecret)
}

type RegisterInput struct {
	Name     string
	Email    string
	Phone    string
	Password string
}

var ErrInvalidInput = errors.New("invalid input")
var ErrEmailAlreadyExists = errors.New("email already exists")

func validName(name string) bool {
	length := utf8.RuneCountInString(name)
	return length >= 2 && length <= 100 && !strings.ContainsRune(name, 0)
}

func validEmail(email string) bool {
	address, err := mail.ParseAddress(email)
	return err == nil && address.Address == email
}

func validPhone(phone string) bool {
	matched, _ := regexp.MatchString(`^\+7[0-9]{10}$`, phone)
	return matched
}

func validPassword(password string) bool {
	return len(password) >= 8 && len(password) <= 72 && strings.TrimSpace(password) != ""
}

func hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

func passwordMatches(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

func isDuplicateEmail(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "users_email_key"
}

func (s *Service) Register(ctx context.Context, input RegisterInput) (users.User, string, error) {
	email := strings.TrimSpace(input.Email)
	name := strings.TrimSpace(input.Name)
	phone := strings.TrimSpace(input.Phone)

	if !validName(name) || !validEmail(email) || !validPhone(phone) || !validPassword(input.Password) {
		return users.User{}, "", ErrInvalidInput
	}

	hash, err := hashPassword(input.Password)
	if err != nil {
		return users.User{}, "", err
	}

	user := users.User{
		Name:         name,
		Email:        email,
		Phone:        phone,
		PasswordHash: hash,
		Role:         "client",
	}

	id, err := s.repo.Create(ctx, user)
	if err != nil {
		if isDuplicateEmail(err) {
			return users.User{}, "", ErrEmailAlreadyExists
		}
		return users.User{}, "", err
	}
	user.ID = id
	token, err := s.generateToken(user.ID, user.Role)
	if err != nil {
		return users.User{}, "", err
	}
	return user, token, nil

}

var ErrInvalidEmailOrPassword = errors.New("invalid email or password")

func (s *Service) Login(ctx context.Context, email, password string) (users.User, string, error) {
	inputEmail := strings.TrimSpace(email)
	if !validEmail(inputEmail) || strings.TrimSpace(password) == "" {
		return users.User{}, "", ErrInvalidInput
	}

	user, err := s.repo.GetByEmail(ctx, inputEmail)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return users.User{}, "", ErrInvalidEmailOrPassword
		}
		return users.User{}, "", err
	}

	if !passwordMatches(user.PasswordHash, password) {
		return users.User{}, "", ErrInvalidEmailOrPassword
	}
	token, err := s.generateToken(user.ID, user.Role)
	if err != nil {
		return users.User{}, "", err
	}

	return user, token, nil
}

var ErrUserNotFound = errors.New("user not found")

func (s *Service) GetCurrentUser(ctx context.Context, userID int) (users.User, error) {
	user, err := s.repo.GetByID(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return users.User{}, ErrUserNotFound
		}
		return users.User{}, err
	}

	return user, nil

}

func (s *Service) UpdateProfile(ctx context.Context, userID int, name, email, phone *string) (users.User, error) {
	if name == nil && email == nil && phone == nil {
		return users.User{}, ErrInvalidInput
	}
	if name != nil {
		value := strings.TrimSpace(*name)
		if !validName(value) {
			return users.User{}, ErrInvalidInput
		}
		name = &value
	}
	if email != nil {
		value := strings.TrimSpace(*email)
		if utf8.RuneCountInString(value) > 255 || !validEmail(value) {
			return users.User{}, ErrInvalidInput
		}
		email = &value
	}
	if phone != nil {
		value := strings.TrimSpace(*phone)
		if !validPhone(value) {
			return users.User{}, ErrInvalidInput
		}
		phone = &value
	}

	user, err := s.repo.UpdateProfile(ctx, userID, name, email, phone)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return users.User{}, ErrUserNotFound
	case isDuplicateEmail(err):
		return users.User{}, ErrEmailAlreadyExists
	default:
		return user, err
	}
}

var ErrInvalidCurrentPassword = errors.New("invalid current password")
var ErrSamePassword = errors.New("new password matches current password")
var ErrPasswordChanged = errors.New("password changed concurrently")

func (s *Service) ChangePassword(ctx context.Context, userID int, currentPassword, newPassword string) error {
	if strings.TrimSpace(currentPassword) == "" || len(currentPassword) > 72 || !validPassword(newPassword) {
		return ErrInvalidInput
	}

	oldHash, err := s.repo.GetPasswordHash(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrUserNotFound
	}
	if err != nil {
		return err
	}
	if !passwordMatches(oldHash, currentPassword) {
		return ErrInvalidCurrentPassword
	}
	if passwordMatches(oldHash, newPassword) {
		return ErrSamePassword
	}

	newHash, err := hashPassword(newPassword)
	if err != nil {
		return err
	}
	updated, err := s.repo.UpdatePasswordHash(ctx, userID, oldHash, newHash)
	if err != nil {
		return err
	}
	if !updated {
		return ErrPasswordChanged
	}
	return nil
}

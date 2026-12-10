package auth

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/darkline28/ski-resort/backend/internal/users"
	"golang.org/x/crypto/bcrypt"
)

type profileRepository struct {
	UserRepository
	user    users.User
	updated bool
}

func (r *profileRepository) UpdateProfile(ctx context.Context, id int, name, email, phone *string) (users.User, error) {
	r.updated = true
	r.user.ID = id
	if name != nil {
		r.user.Name = *name
	}
	if email != nil {
		r.user.Email = *email
	}
	if phone != nil {
		r.user.Phone = *phone
	}
	return r.user, nil
}

func (r *profileRepository) GetPasswordHash(ctx context.Context, id int) (string, error) {
	return r.user.PasswordHash, nil
}

func TestProfileValidation(t *testing.T) {
	value := func(s string) *string { return &s }
	for _, tc := range []struct {
		name, email, phone *string
		valid              bool
	}{
		{nil, nil, nil, false},
		{value(" x "), nil, nil, false},
		{nil, value("invalid"), nil, false},
		{nil, nil, value("123"), false},
		{value("  Новое имя  "), nil, nil, true},
	} {
		repo := &profileRepository{user: users.User{Role: "instructor", Email: "existing@example.invalid"}}
		service := NewService(repo, nil, 0)
		user, err := service.UpdateProfile(context.Background(), 22, tc.name, tc.email, tc.phone)
		if (err == nil) != tc.valid || repo.updated != tc.valid {
			t.Fatalf("valid=%v, got %v", tc.valid, err)
		}
		if tc.valid && (user.Name != "Новое имя" || user.ID != 22 || user.Role != "instructor" || user.Email != "existing@example.invalid") {
			t.Fatal(user)
		}
	}
}

func TestPasswordRules(t *testing.T) {
	for _, tc := range []struct {
		password string
		valid    bool
	}{
		{"1234567", false}, {"12345678", true}, {"        ", false},
		{strings.Repeat("я", 36), true}, {strings.Repeat("я", 37), false},
	} {
		if validPassword(tc.password) != tc.valid {
			t.Errorf("validation mismatch for %d bytes", len(tc.password))
		}
	}
	old := "Old-password!"
	hash, err := bcrypt.GenerateFromPassword([]byte(old), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(&profileRepository{user: users.User{PasswordHash: string(hash)}}, nil, 0)
	for _, tc := range []struct {
		current, new string
		want         error
	}{
		{"wrong", "New-password!", ErrInvalidCurrentPassword},
		{old, "short", ErrInvalidInput},
		{old, old, ErrSamePassword},
	} {
		if err := service.ChangePassword(context.Background(), 22, tc.current, tc.new); !errors.Is(err, tc.want) {
			t.Fatalf("got %v, want %v", err, tc.want)
		}
	}
}

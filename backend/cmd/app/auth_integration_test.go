package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/darkline28/ski-resort/backend/internal/auth"
	authapi "github.com/darkline28/ski-resort/backend/internal/auth/api"
	"github.com/darkline28/ski-resort/backend/internal/middleware"
	"github.com/darkline28/ski-resort/backend/internal/users"
	"golang.org/x/crypto/bcrypt"
)

func TestAuthTask6Integration(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	pool := disposableDatabase(t)
	repo := users.NewPostgresRepository(pool)
	secret := []byte("only-for-the-private-auth-integration-test")
	mux := http.NewServeMux()
	authHandler := auth.NewHandler(auth.NewService(repo, secret, time.Hour))
	authapi.HandlerFromMux(authapi.NewStrictHandler(authHandler, nil), mux)
	handler := middleware.AuthMiddleware(secret, mux)

	const oldPassword = "Task6-old-password!"
	const newPassword = "Task6-new-password!"
	const candidateA = "Task6-race-password-A!"
	const candidateB = "Task6-race-password-B!"
	request := func(method, path, token, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		resp := httptest.NewRecorder()
		handler.ServeHTTP(resp, req)
		return resp
	}
	expect := func(t *testing.T, resp *httptest.ResponseRecorder, status int, errorCode string) {
		t.Helper()
		if resp.Code != status {
			t.Fatalf("want HTTP %d, received %d %s", status, resp.Code, resp.Body)
		}
		for _, secret := range []string{oldPassword, newPassword, candidateA, candidateB, "password_hash", "PasswordHash", "$2a$", "$2b$", "$2y$"} {
			if strings.Contains(resp.Body.String(), secret) {
				t.Fatal("response contains credential material")
			}
		}
		if errorCode != "" {
			var body struct{ Error string }
			if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil || body.Error != errorCode {
				t.Fatalf("want %q, got %s (%v)", errorCode, resp.Body, err)
			}
		}
	}
	toJSON := func(fields map[string]string) string {
		data, err := json.Marshal(fields)
		if err != nil {
			panic(err)
		}
		return string(data)
	}
	login := func(t *testing.T, email, password string, status int) string {
		t.Helper()
		body := toJSON(map[string]string{"email": email, "password": password})
		resp := request(http.MethodPost, "/auth/login", "", body)
		expect(t, resp, status, "")
		if status != 200 {
			return ""
		}
		var result struct {
			Token string `json:"access_token"`
		}
		if err := json.Unmarshal(resp.Body.Bytes(), &result); err != nil || result.Token == "" {
			t.Fatalf("login did not return a JWT (%v)", err)
		}
		return result.Token
	}
	change := func(token, current, next string) *httptest.ResponseRecorder {
		return request(http.MethodPut, "/auth/password", token, toJSON(map[string]string{"current_password": current, "new_password": next}))
	}
	readProfile := func(t *testing.T, resp *httptest.ResponseRecorder) authapi.GetUser200JSONResponse {
		t.Helper()
		expect(t, resp, 200, "")
		var profile authapi.GetUser200JSONResponse
		if err := json.Unmarshal(resp.Body.Bytes(), &profile); err != nil {
			t.Fatal(err)
		}
		return profile
	}
	seedHash, err := bcrypt.GenerateFromPassword([]byte(oldPassword), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	seed := func(t *testing.T, email, role string) int {
		t.Helper()
		user := users.User{Name: "Original user", Email: email, Phone: "+70000000000", PasswordHash: string(seedHash), Role: role}
		id, err := repo.Create(ctx, user)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if _, err := pool.Exec(ctx, "DELETE FROM users WHERE id = $1", id); err != nil {
				t.Error(err)
			}
		})
		return id
	}
	const occupiedEmail = "taken-task6@example.invalid"
	seed(t, occupiedEmail, "client")

	t.Run("JWT required", func(t *testing.T) {
		for _, token := range []string{"", "invalid-jwt"} {
			expect(t, request(http.MethodPatch, "/auth/me", token, `{"name":"New name"}`), 401, "")
			expect(t, change(token, oldPassword, newPassword), 401, "")
		}
		expect(t, request(http.MethodGet, "/auth/me", "", ""), 401, "")
	})
	for _, role := range []string{"client", "instructor", "admin"} {
		t.Run(role, func(t *testing.T) {
			email := role + "-task6@example.invalid"
			id := seed(t, email, role)
			token := login(t, email, oldPassword, 200)
			initial := readProfile(t, request(http.MethodGet, "/auth/me", token, ""))
			if initial.Id != id || string(initial.Role) != role {
				t.Fatalf("unexpected initial profile: %+v", initial)
			}

			updatedEmail := "updated-" + email
			full := toJSON(map[string]string{"name": "  New Name  ", "email": " " + updatedEmail + " ", "phone": "+71111111111"})
			current := readProfile(t, request(http.MethodPatch, "/auth/me", token, full))
			if current.Id != id || current.Name != "New Name" || string(current.Email) != updatedEmail || current.Phone != "+71111111111" || string(current.Role) != role {
				t.Fatalf("unexpected updated profile: %+v", current)
			}
			partial := readProfile(t, request(http.MethodPatch, "/auth/me", token, `{"name":"Partial Name"}`))
			current.Name = "Partial Name"
			if partial != current {
				t.Fatalf("partial update changed other fields: %+v", partial)
			}

			for _, invalid := range []struct {
				body, errorCode string
				status          int
			}{
				{`{"email":"invalid-email"}`, "invalid_input", 400},
				{toJSON(map[string]string{"email": occupiedEmail, "name": "Do not apply"}), "email_already_exists", 409},
				{`{"phone":"12345"}`, "invalid_input", 400},
				{`{"name":"X"}`, "invalid_input", 400},
				{`{"name":"A\u0000B"}`, "invalid_input", 400},
				{`{"role":"admin","name":"Do not apply"}`, "", 400},
				{`{"id":999,"name":"Do not apply"}`, "", 400},
				{`{"created_at":"2026-01-01","name":"Do not apply"}`, "", 400},
				{`{"password_hash":"fake"}`, "", 400},
				{`{"email":null,"name":"Do not apply"}`, "", 400},
				{`{"name":32}`, "", 400},
				{`{}`, "invalid_input", 400},
			} {
				expect(t, request(http.MethodPatch, "/auth/me", token, invalid.body), invalid.status, invalid.errorCode)
			}
			if stored := readProfile(t, request(http.MethodGet, "/auth/me", token, "")); stored != current {
				t.Fatalf("invalid requests changed profile: %+v", stored)
			}

			expect(t, change(token, "wrong-current", newPassword), 400, "invalid_current_password")
			for _, invalid := range []string{"short", "        ", strings.Repeat("x", 73), ""} {
				expect(t, change(token, oldPassword, invalid), 400, "invalid_input")
			}
			expect(t, change(token, oldPassword, oldPassword), 400, "same_password")
			expect(t, change(token, oldPassword, oldPassword+"\x00"+oldPassword), 400, "same_password")
			expect(t, request(http.MethodPut, "/auth/password", token, "{}"), 400, "invalid_input")

			resp := change(token, oldPassword, newPassword)
			expect(t, resp, 204, "")
			if resp.Body.Len() != 0 {
				t.Fatal("password response must have an empty body")
			}
			hash, err := repo.GetPasswordHash(ctx, id)
			if err != nil || hash == newPassword || bcrypt.CompareHashAndPassword([]byte(hash), []byte(newPassword)) != nil {
				t.Fatal("new password was not stored as a matching bcrypt hash")
			}
			login(t, updatedEmail, oldPassword, 401)
			newToken := login(t, updatedEmail, newPassword, 200)
			login(t, email, newPassword, 401)
			readProfile(t, request(http.MethodGet, "/auth/me", newToken, ""))
			readProfile(t, request(http.MethodGet, "/auth/me", token, ""))
		})
	}
	t.Run("password CAS rejects second queued update", func(t *testing.T) {
		const email = "race-task6@example.invalid"
		userID := seed(t, email, "client")
		token := login(t, email, oldPassword, 200)
		tx, err := pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx)
		if _, err := tx.Exec(ctx, "SELECT id FROM users WHERE id = $1 FOR UPDATE", userID); err != nil {
			t.Fatal(err)
		}

		type result struct {
			password string
			response *httptest.ResponseRecorder
		}
		done := make(chan result, 2)
		go func() { done <- result{candidateA, change(token, oldPassword, candidateA)} }()
		go func() { done <- result{candidateB, change(token, oldPassword, candidateB)} }()
		waitCtx, stopWaiting := context.WithTimeout(ctx, 5*time.Second)
		defer stopWaiting()
		for {
			var waiting int
			err := pool.QueryRow(waitCtx, "SELECT count(*) FROM pg_stat_activity WHERE datname=current_database() AND wait_event_type='Lock' AND query LIKE 'UPDATE users SET password_hash%'").Scan(&waiting)
			if err != nil {
				t.Fatal(err)
			}
			if waiting == 2 {
				break
			}
			time.Sleep(5 * time.Millisecond)
		}
		if err := tx.Commit(ctx); err != nil {
			t.Fatal(err)
		}
		first, second := <-done, <-done
		if first.response.Code != 204 {
			first, second = second, first
		}
		expect(t, first.response, 204, "")
		expect(t, second.response, 409, "password_changed")
		login(t, email, first.password, 200)
		login(t, email, second.password, 401)
		login(t, email, oldPassword, 401)
	})
	t.Run("registration remains compatible", func(t *testing.T) {
		const email = "register-task6@example.invalid"
		t.Cleanup(func() { _, _ = pool.Exec(ctx, "DELETE FROM users WHERE email = $1", email) })
		body := toJSON(map[string]string{"name": "Registered user", "email": email, "phone": "+72222222222", "password": oldPassword})
		expect(t, request(http.MethodPost, "/auth/register", "", body), 201, "")
		expect(t, request(http.MethodPost, "/auth/register", "", body), 409, "email_already_exists")
		login(t, email, oldPassword, 200)
	})
}

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/darkline28/ski-resort/backend/internal/admin"
	adminapi "github.com/darkline28/ski-resort/backend/internal/admin/api"
	"github.com/darkline28/ski-resort/backend/internal/bookings"
	bookingsapi "github.com/darkline28/ski-resort/backend/internal/bookings/api"
	"github.com/darkline28/ski-resort/backend/internal/instructors"
	instructorsapi "github.com/darkline28/ski-resort/backend/internal/instructors/api"
	"github.com/darkline28/ski-resort/backend/internal/middleware"
	"github.com/golang-jwt/jwt/v5"
)

func TestLessonStatusVerification(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	pool := disposableDatabase(t)
	if err := pool.Ping(ctx); err != nil {
		t.Fatal(err)
	}

	id := func(t *testing.T, sql string, args ...any) int {
		t.Helper()
		var id int
		if err := pool.QueryRow(ctx, sql, args...).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	newUser := func(role, name string) int {
		return id(t, "INSERT INTO users (name, email, phone, password_hash, role) VALUES ($1, $2, '+70000000000', 'unused', $3) RETURNING id", name, name+"@example.invalid", role)
	}
	client := newUser("client", "task5-client")
	otherClient := newUser("client", "task5-other-client")
	instructorUser := newUser("instructor", "task5-teacher")
	otherInstructorUser := newUser("instructor", "task5-other-teacher")
	adminUser := newUser("admin", "task5-admin")
	instructor := id(t, "INSERT INTO instructors (user_id, specialization, experience_years) VALUES ($1, 'ski', 1) RETURNING id", instructorUser)
	otherInstructor := id(t, "INSERT INTO instructors (user_id, specialization, experience_years) VALUES ($1, 'ski', 1) RETURNING id", otherInstructorUser)
	service := id(t, "INSERT INTO services (name, duration_minutes, price) VALUES ('Test ski lesson', 60, 100) RETURNING id")

	now := time.Now()
	makeBooking := func(t *testing.T, instructorID int, startsOffset time.Duration, status string) int {
		t.Helper()
		start := now.Add(startsOffset)
		bookingID := id(t, "INSERT INTO lesson_bookings (user_id, instructor_id, service_id, starts_at, ends_at, status, total_price) VALUES ($1, $2, $3, $4, $5, $6, 100) RETURNING id", client, instructorID, service, start, start.Add(time.Hour), status)
		t.Cleanup(func() {
			if _, err := pool.Exec(ctx, "DELETE FROM lesson_bookings WHERE id = $1", bookingID); err != nil {
				t.Error(err)
			}
		})
		return bookingID
	}
	currentStatus := func(t *testing.T, bookingID int) string {
		t.Helper()
		var status string
		if err := pool.QueryRow(ctx, "SELECT status FROM lesson_bookings WHERE id = $1", bookingID).Scan(&status); err != nil {
			t.Fatal(err)
		}
		return status
	}

	adminRepo := admin.NewPostgresRepository(pool)
	adminHandler := admin.NewHandler(admin.NewService(adminRepo))
	instructorHandler := instructors.NewHandler(instructors.NewInstructorService(instructors.NewPostgresRepository(pool)))
	bookingsHandler := bookings.NewHandler(bookings.NewService(bookings.NewPostgresRepository(pool)))
	mux := http.NewServeMux()
	adminapi.HandlerFromMux(adminapi.NewStrictHandler(adminHandler, nil), mux)
	instructorsapi.HandlerFromMux(instructorsapi.NewStrictHandler(instructorHandler, nil), mux)
	bookingsapi.HandlerFromMux(bookingsapi.NewStrictHandler(bookingsHandler, nil), mux)

	secret := []byte("only-for-the-private-lesson-integration-test")
	handler := middleware.AuthMiddleware(secret, mux)
	token := func(userID int, role string) string {
		claims := middleware.Claims{Role: role, RegisteredClaims: jwt.RegisteredClaims{Subject: fmt.Sprint(userID), ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour))}}
		token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(secret)
		if err != nil {
			t.Fatal(err)
		}
		return token
	}
	adminToken, instructorToken := token(adminUser, "admin"), token(instructorUser, "instructor")
	clientToken, otherClientToken := token(client, "client"), token(otherClient, "client")
	adminPath := "/admin/lesson-bookings/%d"
	instructorPath := "/instructors/me/bookings/%d/status"
	cancelPath := "/lesson-bookings/%d/cancel"
	request := func(route string, bookingID int, token, status string) *httptest.ResponseRecorder {
		var body string
		if status != "" {
			body = fmt.Sprintf("{\"status\":%q}", status)
		}
		req := httptest.NewRequest(http.MethodPatch, fmt.Sprintf(route, bookingID), strings.NewReader(body))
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
	expect := func(t *testing.T, resp *httptest.ResponseRecorder, code int, status string) {
		t.Helper()
		if resp.Code != code {
			t.Fatalf("want HTTP %d, received %d %s", code, resp.Code, resp.Body)
		}
		if status != "" {
			var body struct{ Status string }
			if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil || body.Status != status {
				t.Fatalf("want JSON status %q, got %s (%v)", status, resp.Body, err)
			}
		}
	}
	for _, actor := range []struct {
		name, path, token string
	}{{"admin", adminPath, adminToken}, {"instructor", instructorPath, instructorToken}} {
		t.Run(actor.name, func(t *testing.T) {
			for _, step := range []struct {
				name            string
				start           time.Duration
				initial, target string
				code            int
			}{
				{"completion with 50 minutes remaining", -10 * time.Minute, "confirmed", "completed", 409},
				{"completion after end", -90 * time.Minute, "confirmed", "completed", 200},
				{"no-show before start", 30 * time.Minute, "confirmed", "no_show", 409},
				{"no-show immediately after start", -time.Second, "confirmed", "no_show", 200},
				{"no-show after end", -90 * time.Minute, "confirmed", "no_show", 200},
				{"completed is final", -90 * time.Minute, "completed", "no_show", 409},
				{"cancelled is final", -90 * time.Minute, "cancelled", "completed", 409},
				{"no-show is final", -90 * time.Minute, "no_show", "completed", 409},
				{"same final status cannot be set again", -90 * time.Minute, "completed", "completed", 409},
				{"invalid target", -90 * time.Minute, "confirmed", "confirmed", 400},
			} {
				t.Run(step.name, func(t *testing.T) {
					bookingID := makeBooking(t, instructor, step.start, step.initial)
					expected, responseStatus := step.initial, ""
					if step.code == 200 {
						expected, responseStatus = step.target, step.target
					}
					expect(t, request(actor.path, bookingID, actor.token, step.target), step.code, responseStatus)
					if status := currentStatus(t, bookingID); status != expected {
						t.Fatalf("want stored status %q, got %q", expected, status)
					}
				})
			}
		})
	}
	t.Run("access control and booking ownership", func(t *testing.T) {
		bookingID := makeBooking(t, otherInstructor, -90*time.Minute, "confirmed")
		expect(t, request(instructorPath, bookingID, "", "completed"), 401, "")
		expect(t, request(instructorPath, bookingID, clientToken, "completed"), 403, "")
		expect(t, request(instructorPath, bookingID, instructorToken, "completed"), 404, "")
		expect(t, request(adminPath, bookingID, clientToken, "completed"), 403, "")
		expect(t, request(adminPath, bookingID, instructorToken, "completed"), 403, "")
		expect(t, request(adminPath, 2147483647, adminToken, "completed"), 404, "")
		expect(t, request(adminPath, bookingID, adminToken, "completed"), 200, "completed")
	})
	t.Run("other own-lesson repository entry point", func(t *testing.T) {
		bookingID := makeBooking(t, instructor, -10*time.Minute, "confirmed")
		if _, err := adminRepo.UpdateOwnLessonBookingStatus(ctx, otherInstructorUser, bookingID, "no_show"); !errors.Is(err, admin.ErrNotFound) {
			t.Fatalf("want not found, got %v", err)
		}
		if _, err := adminRepo.UpdateOwnLessonBookingStatus(ctx, instructorUser, bookingID, "completed"); !errors.Is(err, admin.ErrInvalidTransition) {
			t.Fatalf("want invalid transition, got %v", err)
		}
		result, err := adminRepo.UpdateOwnLessonBookingStatus(ctx, instructorUser, bookingID, "no_show")
		if err != nil || result.Status != "no_show" {
			t.Fatalf("unexpected result %+v, %v", result, err)
		}
	})
	t.Run("admin cancels only before start", func(t *testing.T) {
		past := makeBooking(t, instructor, -90*time.Minute, "confirmed")
		future := makeBooking(t, instructor, 30*time.Minute, "confirmed")
		expect(t, request(adminPath, past, adminToken, "cancelled"), 409, "")
		expect(t, request(instructorPath, future, instructorToken, "cancelled"), 400, "")
		expect(t, request(adminPath, future, adminToken, "cancelled"), 200, "cancelled")
		expect(t, request(adminPath, future, adminToken, "cancelled"), 409, "")
	})
	t.Run("client cancels only their own future booking", func(t *testing.T) {
		past := makeBooking(t, instructor, -10*time.Minute, "confirmed")
		future := makeBooking(t, instructor, 90*time.Minute, "confirmed")
		expect(t, request(cancelPath, past, clientToken, ""), 409, "")
		expect(t, request(cancelPath, future, otherClientToken, ""), 403, "")
		expect(t, request(cancelPath, future, clientToken, ""), 200, "cancelled")
		expect(t, request(cancelPath, future, clientToken, ""), 409, "")
	})
	for _, race := range []struct {
		name                    string
		start                   time.Duration
		adminTarget             string
		path, token, nextTarget string
	}{
		{"concurrent completion and no-show", -90 * time.Minute, "completed", instructorPath, instructorToken, "no_show"},
		{"concurrent admin and client cancellation", 90 * time.Minute, "cancelled", cancelPath, clientToken, ""},
	} {
		t.Run(race.name, func(t *testing.T) {
			bookingID := makeBooking(t, instructor, race.start, "confirmed")
			tx, err := pool.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback(ctx)
			if _, err := tx.Exec(ctx, "SELECT id FROM lesson_bookings WHERE id = $1 FOR UPDATE", bookingID); err != nil {
				t.Fatal(err)
			}
			results := make(chan *httptest.ResponseRecorder, 2)
			go func() { results <- request(adminPath, bookingID, adminToken, race.adminTarget) }()
			go func() { results <- request(race.path, bookingID, race.token, race.nextTarget) }()
			waitCtx, stopWaiting := context.WithTimeout(ctx, 3*time.Second)
			defer stopWaiting()
			for {
				var waiting int
				err := pool.QueryRow(waitCtx, "SELECT count(*) FROM pg_stat_activity WHERE datname=current_database() AND wait_event_type='Lock' AND query LIKE '%UPDATE lesson_bookings%'").Scan(&waiting)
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
			first, second := <-results, <-results
			if first.Code != 200 {
				first, second = second, first
			}
			expect(t, first, 200, currentStatus(t, bookingID))
			expect(t, second, 409, "")
		})
	}
}

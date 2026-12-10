package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/darkline28/ski-resort/backend/internal/admin"
	adminapi "github.com/darkline28/ski-resort/backend/internal/admin/api"
	"github.com/darkline28/ski-resort/backend/internal/bookings"
	bookingsapi "github.com/darkline28/ski-resort/backend/internal/bookings/api"
	"github.com/darkline28/ski-resort/backend/internal/instructors"
	instapi "github.com/darkline28/ski-resort/backend/internal/instructors/api"
	"github.com/darkline28/ski-resort/backend/internal/middleware"
	"github.com/darkline28/ski-resort/backend/internal/rental"
	rentalapi "github.com/darkline28/ski-resort/backend/internal/rental/api"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type fixture struct {
	t                                                  *testing.T
	pool                                               *pgxpool.Pool
	ctx                                                context.Context
	client, other, instructor, teacher, admin, service int
	otherTeacher                                       int
	handler                                            http.Handler
	secret                                             []byte
}

func setup(t *testing.T) *fixture {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	t.Cleanup(cancel)
	pool := disposableDatabase(t)
	f := &fixture{t: t, pool: pool, ctx: ctx, secret: []byte("only-for-disposable-ski-resort-tests")}
	makeUser := func(role string) int {
		id := f.id("INSERT INTO users(name,email,phone,password_hash,role) VALUES($1,$2,'+70000000000','unused',$1) RETURNING id", role, fmt.Sprintf("test-%s-%d@example.invalid", role, time.Now().UnixNano()))
		t.Cleanup(func() { f.exec("DELETE FROM users WHERE id=$1", id) })
		return id
	}
	f.client = makeUser("client")
	f.other = makeUser("client")
	f.teacher = makeUser("instructor")
	f.admin = makeUser("admin")
	f.instructor = f.id("INSERT INTO instructors(user_id,specialization,experience_years) VALUES($1,'ski',1) RETURNING id", f.teacher)
	f.service = f.id("INSERT INTO services(name,duration_minutes,price) VALUES('Lesson',30,100) RETURNING id")
	t.Cleanup(func() {
		f.exec("DELETE FROM lesson_bookings WHERE instructor_id=$1", f.instructor)
		f.exec("DELETE FROM instructor_schedules WHERE instructor_id=$1", f.instructor)
		f.exec("DELETE FROM instructor_services WHERE instructor_id=$1", f.instructor)
		f.exec("DELETE FROM instructors WHERE id=$1", f.instructor)
		f.exec("DELETE FROM services WHERE id=$1", f.service)
	})
	f.exec("INSERT INTO instructor_services(instructor_id,service_id) VALUES($1,$2)", f.instructor, f.service)
	mux := http.NewServeMux()
	adminapi.HandlerFromMux(adminapi.NewStrictHandler(admin.NewHandler(admin.NewService(admin.NewPostgresRepository(pool))), nil), mux)
	instapi.HandlerFromMux(instapi.NewStrictHandler(instructors.NewHandler(instructors.NewInstructorService(instructors.NewPostgresRepository(pool))), nil), mux)
	bookingsapi.HandlerFromMux(bookingsapi.NewStrictHandler(bookings.NewHandler(bookings.NewService(bookings.NewPostgresRepository(pool))), nil), mux)
	rentalapi.HandlerFromMux(rentalapi.NewStrictHandler(rental.NewHandler(rental.NewService(rental.NewPostgresRepository(pool))), nil), mux)
	f.handler = middleware.AuthMiddleware(f.secret, mux)
	return f
}

func (f *fixture) exec(query string, args ...any) {
	f.t.Helper()
	if _, err := f.pool.Exec(f.ctx, query, args...); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixture) id(query string, args ...any) int {
	f.t.Helper()
	var id int
	if err := f.pool.QueryRow(f.ctx, query, args...).Scan(&id); err != nil {
		f.t.Fatal(err)
	}
	return id
}

func (f *fixture) request(method, path, role, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	user := map[string]int{"admin": f.admin, "client": f.client, "instructor": f.teacher, "other": f.other, "other-instructor": f.otherTeacher}[role]
	if user > 0 {
		if role == "other" {
			role = "client"
		} else if role == "other-instructor" {
			role = "instructor"
		}
		claims := middleware.Claims{Role: role, RegisteredClaims: jwt.RegisteredClaims{Subject: fmt.Sprint(user)}}
		token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(f.secret)
		if err != nil {
			panic(err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	f.handler.ServeHTTP(w, req)
	return w
}

func (f *fixture) check(w *httptest.ResponseRecorder, status int, out any) {
	f.t.Helper()
	if w.Code != status {
		f.t.Fatalf("expected %d, received %d %s", status, w.Code, w.Body)
	}
	if out != nil {
		if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
			f.t.Fatal(err)
		}
	}
}

func (f *fixture) booking(client int, start, end time.Time, status string) int {
	return f.id("INSERT INTO lesson_bookings(user_id,instructor_id,service_id,starts_at,ends_at,status,total_price) VALUES($1,$2,$3,$4,$5,$6,100) RETURNING id", client, f.instructor, f.service, start, end, status)
}

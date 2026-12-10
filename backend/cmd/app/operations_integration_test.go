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
	instapi "github.com/darkline28/ski-resort/backend/internal/instructors/api"
	"github.com/darkline28/ski-resort/backend/internal/middleware"
	"github.com/darkline28/ski-resort/backend/internal/rental"
	rentalapi "github.com/darkline28/ski-resort/backend/internal/rental/api"
	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type fixture struct {
	t                                                  *testing.T
	pool                                               *pgxpool.Pool
	ctx                                                context.Context
	client, other, instructor, teacher, admin, service int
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
	user := map[string]int{"admin": f.admin, "client": f.client, "instructor": f.teacher, "other": f.other}[role]
	if user > 0 {
		if role == "other" {
			role = "client"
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

func TestInstructorCalendar(t *testing.T) {
	f := setup(t)
	loc, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2030, 1, 1, 9, 0, 0, 0, loc)
	f.exec("INSERT INTO instructor_schedules(instructor_id,starts_at,ends_at) VALUES($1,$2,$3),($1,$4,$5)", f.instructor, start, start.Add(6*time.Hour), start.Add(-10*time.Hour), start.Add(-8*time.Hour))
	f.booking(f.client, start, start.Add(time.Hour), "confirmed")
	f.booking(f.client, start.Add(3*time.Hour), start.Add(4*time.Hour), "cancelled")
	f.booking(f.client, start.Add(4*time.Hour), start.Add(5*time.Hour), "confirmed")
	path := "/instructor/calendar?date_from=2030-01-01&date_to=2030-01-01&instructor_id=999"
	f.check(f.request("GET", path, "", ""), 401, nil)
	for _, role := range []string{"client", "admin"} {
		f.check(f.request("GET", path, role, ""), 403, nil)
	}
	var result struct {
		Schedules []struct {
			StartsAt time.Time `json:"starts_at"`
		}
		Bookings []struct{ Status string }
		Free     []struct {
			StartsAt time.Time `json:"starts_at"`
			EndsAt   time.Time `json:"ends_at"`
		}
	}
	f.check(f.request("GET", path, "instructor", ""), 200, &result)
	if len(result.Schedules) != 2 || len(result.Bookings) != 3 || len(result.Free) != 3 || !result.Schedules[0].StartsAt.Equal(time.Date(2030, 1, 1, 0, 0, 0, 0, loc)) || !result.Free[1].EndsAt.Equal(start.Add(4*time.Hour)) {
		t.Fatalf("unexpected calendar: %+v", result)
	}
	f.check(f.request("GET", "/instructor/calendar?date_from=2030-01-02&date_to=2030-01-01", "instructor", ""), 400, nil)
	f.check(f.request("GET", "/instructor/calendar?date_from=2030-01-02&date_to=2030-01-03", "instructor", ""), 200, &result)
	if result.Schedules == nil || result.Bookings == nil || result.Free == nil || len(result.Schedules)+len(result.Bookings)+len(result.Free) != 0 {
		t.Fatalf("expected empty arrays: %+v", result)
	}
}

func TestInstructorTimeOff(t *testing.T) {
	f := setup(t)
	other := setup(t)
	loc, _ := time.LoadLocation("Europe/Moscow")
	date := time.Now().In(loc).AddDate(0, 0, 2)
	start := time.Date(date.Year(), date.Month(), date.Day(), 9, 0, 0, 0, loc)
	schedule := f.id("INSERT INTO instructor_schedules(instructor_id,starts_at,ends_at) VALUES($1,$2,$3) RETURNING id", f.instructor, start, start.Add(8*time.Hour))
	t.Cleanup(func() { f.exec("DELETE FROM instructor_time_off WHERE instructor_id=$1", f.instructor) })
	base := "/instructor/time-off"
	body := func(from time.Time) string {
		return fmt.Sprintf(`{"starts_at":%q,"ends_at":%q,"reason":"Обед"}`, from.Format(time.RFC3339), from.Add(30*time.Minute).Format(time.RFC3339))
	}
	f.check(f.request("POST", base, "instructor", body(start.Add(-time.Hour))), 409, nil)
	f.check(f.request("POST", base, "instructor", body(start.AddDate(0, 0, -5))), 400, nil)
	var block struct {
		Id     int
		Reason string
	}
	f.check(f.request("POST", base, "instructor", body(start.Add(time.Hour))), 201, &block)
	if block.Reason != "Обед" {
		t.Fatal(block)
	}
	path := fmt.Sprintf("%s/%d", base, block.Id)
	f.check(other.request("PUT", path, "instructor", body(start)), 404, nil)
	f.check(other.request("DELETE", path, "instructor", ""), 404, nil)
	f.check(f.request("POST", base, "instructor", body(start.Add(time.Hour))), 409, nil)
	f.check(f.request("PUT", path, "instructor", body(start.Add(2*time.Hour))), 200, nil)
	f.check(f.request("GET", base, "instructor", ""), 200, nil)
	f.check(f.request("DELETE", fmt.Sprintf("/admin/instructors/%d/schedules/%d", f.instructor, schedule), "admin", ""), 409, nil)
	f.booking(f.client, start.Add(3*time.Hour), start.Add(4*time.Hour), "confirmed")
	f.check(f.request("POST", base, "instructor", body(start.Add(3*time.Hour))), 409, nil)
	slotPath := fmt.Sprintf("/instructors/%d/available-slots?service_id=%d&date=%s", f.instructor, f.service, start.Format("2006-01-02"))
	var slots []struct {
		StartsAt time.Time `json:"starts_at"`
	}
	f.check(f.request("GET", slotPath, "", ""), 200, &slots)
	if len(slots) == 0 {
		t.Fatal("expected available slots")
	}
	for _, s := range slots {
		if s.StartsAt.Equal(start.Add(2 * time.Hour)) {
			t.Fatal("blocked slot advertised")
		}
	}
	calendarPath := fmt.Sprintf("/instructor/calendar?date_from=%s&date_to=%s", start.Format("2006-01-02"), start.Format("2006-01-02"))
	var calendar struct {
		TimeOff []struct{ Id int } `json:"time_off"`
	}
	f.check(f.request("GET", calendarPath, "instructor", ""), 200, &calendar)
	if len(calendar.TimeOff) != 1 || calendar.TimeOff[0].Id != block.Id {
		t.Fatal(calendar)
	}
	f.check(f.request("DELETE", path, "instructor", ""), 204, nil)
	raceStart := start.Add(5 * time.Hour)
	bookingBody := fmt.Sprintf(`{"instructor_id":%d,"service_id":%d,"starts_at":%q}`, f.instructor, f.service, raceStart.Format(time.RFC3339))
	outcomes := make(chan int, 2)
	go func() { outcomes <- f.request("POST", "/lesson-bookings", "other", bookingBody).Code }()
	go func() { outcomes <- f.request("POST", base, "instructor", body(raceStart)).Code }()
	a, b := <-outcomes, <-outcomes
	if !(a == 201 && b == 409 || a == 409 && b == 201) {
		t.Fatalf("expected one winner: %d %d", a, b)
	}
}

func (f *fixture) equipment() (int, int, func(string, string, int) int) {
	category := f.id("INSERT INTO equipment_categories(name,code) VALUES($1,$2) RETURNING id", fmt.Sprint("Testing ", f.client), fmt.Sprint("testing_", f.client))
	model := f.id("INSERT INTO equipment(category_id,name,price_per_hour,sport_type) VALUES($1,'Skis',100,'ski') RETURNING id", category)
	f.t.Cleanup(func() {
		f.exec("DELETE FROM equipment_unit_history WHERE equipment_unit_id IN (SELECT e.id FROM equipment_units e JOIN equipment m ON m.id=e.equipment_id WHERE m.category_id=$1)", category)
		f.exec("DELETE FROM equipment_booking_items WHERE booking_id IN(SELECT id FROM equipment_bookings WHERE user_id IN ($1,$2))", f.client, f.other)
		f.exec("DELETE FROM booked_equipment_sets WHERE booking_id IN(SELECT id FROM equipment_bookings WHERE user_id IN ($1,$2))", f.client, f.other)
		f.exec("DELETE FROM equipment_bookings WHERE user_id IN ($1,$2)", f.client, f.other)
		f.exec("DELETE FROM equipment_set_items WHERE equipment_category_id=$1", category)
		f.exec("DELETE FROM equipment_sets WHERE name=$1", fmt.Sprint("Set ", f.client))
		f.exec("DELETE FROM equipment_units WHERE equipment_id IN(SELECT id FROM equipment WHERE category_id=$1)", category)
		f.exec("DELETE FROM equipment WHERE category_id=$1", category)
		f.exec("DELETE FROM equipment_categories WHERE id=$1", category)
	})
	addUnit := func(size, status string, model int) int {
		return f.id("INSERT INTO equipment_units(equipment_id,inventory_number,size,status) VALUES($1,$2,$3,$4) RETURNING id", model, fmt.Sprint("test-unit-", time.Now().UnixNano()), size, status)
	}
	return category, model, addUnit
}

func (f *fixture) rental(unit int, start, end time.Time, status string, client int) int {
	id := f.id("INSERT INTO equipment_bookings(user_id,starts_at,ends_at,status,total_price) VALUES($1,$2,$3,$4,100) RETURNING id", client, start, end, status)
	f.exec("INSERT INTO equipment_booking_items(booking_id,equipment_unit_id,item_total_price) VALUES($1,$2,100)", id, unit)
	return id
}

func TestRentalReplacement(t *testing.T) {
	f := setup(t)
	category, model, unit := f.equipment()
	start := time.Now().Add(time.Hour)
	end := start.Add(time.Hour)
	old := unit("160", "available", model)
	next := unit("160", "available", model)
	badSize := unit("161", "available", model)
	repair := unit("160", "maintenance", model)
	occupied := unit("160", "available", model)
	issued := unit("160", "available", model)
	otherModel := f.id("INSERT INTO equipment(category_id,name,price_per_hour,sport_type) VALUES($1,'Other skis',100,'ski') RETURNING id", category)
	wrongModel := unit("160", "available", otherModel)
	booking := f.rental(old, start, end, "confirmed", f.client)
	f.rental(occupied, start, end, "confirmed", f.other)
	f.rental(issued, start.Add(-4*time.Hour), start.Add(-2*time.Hour), "issued", f.other)
	set := f.id("INSERT INTO equipment_sets(name,sport_type,age_group,price_per_hour,is_active) VALUES($1,'ski','adult',100,true) RETURNING id", fmt.Sprint("Set ", f.client))
	bookedSet := f.id("INSERT INTO booked_equipment_sets(booking_id,equipment_set_id,total_price) VALUES($1,$2,100) RETURNING id", booking, set)
	f.exec("UPDATE equipment_booking_items SET booked_set_id=$2,item_total_price=NULL WHERE booking_id=$1", booking, bookedSet)
	replace := func(booking, old, next int, role string) *httptest.ResponseRecorder {
		return f.request("POST", fmt.Sprintf("/admin/equipment-bookings/%d/replace-unit", booking), role, fmt.Sprintf(`{"old_unit_id":%d,"new_unit_id":%d,"reason":"Замена"}`, old, next))
	}
	f.check(replace(booking, old, next, "client"), 403, nil)
	f.check(replace(booking, old, old, "admin"), 400, nil)
	f.check(replace(booking, 999999, next, "admin"), 404, nil)
	for _, candidate := range []int{badSize, repair, occupied, issued, wrongModel} {
		f.check(replace(booking, old, candidate, "admin"), 409, nil)
	}
	actualRental := f.rental(unit("160", "available", model), start.Add(-2*time.Hour), end, "issued", f.other)
	f.check(replace(actualRental, old, next, "admin"), 409, nil)
	finalRental := f.rental(unit("160", "available", model), start, end, "cancelled", f.other)
	f.check(replace(finalRental, old, next, "admin"), 409, nil)
	f.check(replace(booking, old, next, "admin"), 200, nil)
	if f.id("SELECT count(*) FROM equipment_booking_items WHERE booking_id=$1 AND equipment_unit_id=$2 AND booked_set_id=$3 AND item_total_price IS NULL", booking, next, bookedSet) != 1 ||
		f.id("SELECT total_price FROM equipment_bookings WHERE id=$1", booking) != 100 ||
		f.id("SELECT count(*) FROM equipment_unit_history WHERE booking_id=$1 AND actor_user_id=$2 AND reason='Замена'", booking, f.admin) != 2 {
		t.Fatal("replacement did not preserve booking and audit")
	}
}

func TestMaintenanceHistory(t *testing.T) {
	f := setup(t)
	_, model, unit := f.equipment()
	create := fmt.Sprintf(`{"equipment_id":%d,"inventory_number":"history-%d","size":"one","status":"available"}`, model, f.client)
	var created struct{ Id int }
	f.check(f.request("POST", "/admin/equipment/units", "admin", create), 201, &created)
	id := created.Id
	path := fmt.Sprintf("/admin/equipment/units/%d", id)
	setStatus := func(status string) *httptest.ResponseRecorder {
		return f.request("PATCH", path, "admin", fmt.Sprintf(`{"status":%q,"reason":"Проверка"}`, status))
	}
	f.check(setStatus("maintenance"), 200, nil)
	start := time.Now().UTC().Truncate(time.Second)
	availability := fmt.Sprintf("/equipment/availability?equipment_id=%d&starts_at=%s&ends_at=%s", model, start.Add(3*time.Hour).Format(time.RFC3339), start.Add(4*time.Hour).Format(time.RFC3339))
	var available []struct {
		Count int `json:"available_quantity"`
	}
	f.check(f.request("GET", availability, "", ""), 200, &available)
	if len(available) != 1 || available[0].Count != 0 {
		t.Fatal(available)
	}
	f.check(setStatus("available"), 200, nil)
	booking := f.rental(id, start.Add(-time.Minute), start.Add(time.Hour), "confirmed", f.client)
	bookingPath := fmt.Sprintf("/admin/equipment-bookings/%d", booking)
	f.check(setStatus("maintenance"), 409, nil)
	f.check(f.request("PATCH", bookingPath, "admin", `{"status":"issued"}`), 200, nil)
	f.check(f.request("PATCH", bookingPath, "admin", `{"status":"issued"}`), 409, nil)
	f.check(setStatus("maintenance"), 409, nil)
	f.check(f.request("PATCH", bookingPath, "admin", `{"status":"returned"}`), 200, nil)
	f.check(f.request("PATCH", bookingPath, "admin", `{"status":"returned"}`), 409, nil)
	var events []struct {
		Action string
		Actor  int `json:"actor_user_id"`
	}
	f.check(f.request("GET", path+"/history", "admin", ""), 200, &events)
	for i, want := range []string{"returned", "issued", "maintenance_completed", "maintenance_started", "created"} {
		if len(events) != 5 || events[i].Action != want || events[i].Actor != f.admin {
			t.Fatal(events)
		}
	}
	f.check(f.request("GET", path+"/history", "client", ""), 403, nil)
	f.check(f.request("GET", "/admin/equipment/units/2147483647/history", "admin", ""), 404, nil)
	status := "maintenance"
	_, err := admin.NewPostgresRepository(f.pool).UpdateEquipmentUnit(f.ctx, id, admin.UpdateEquipmentUnitParams{Status: &status, ActorID: 2147483647})
	if err == nil || f.id("SELECT count(*) FROM equipment_units WHERE id=$1 AND status='available'", id) != 1 {
		t.Fatal("failed audit insert did not roll back unit update", err)
	}
	future := unit("two", "available", model)
	f.rental(future, start.Add(3*time.Hour), start.Add(4*time.Hour), "pending", f.other)
	f.check(f.request("PATCH", fmt.Sprintf("/admin/equipment/units/%d", future), "admin", `{"status":"maintenance"}`), 409, nil)
}

func TestClientTimeline(t *testing.T) {
	f := setup(t)
	_, model, unit := f.equipment()
	now := time.Now().UTC().Truncate(time.Second)
	f.booking(f.client, now.Add(time.Hour), now.Add(2*time.Hour), "confirmed")
	f.booking(f.client, now.Add(-time.Hour), now.Add(30*time.Minute), "confirmed")
	f.booking(f.client, now.Add(-3*time.Hour), now.Add(-2*time.Hour), "completed")
	f.booking(f.other, now.Add(3*time.Hour), now.Add(4*time.Hour), "confirmed")
	active := f.rental(unit("a", "available", model), now.Add(-3*time.Hour), now.Add(-2*time.Hour), "issued", f.client)
	f.exec("UPDATE equipment_bookings SET issued_at=starts_at WHERE id=$1", active)
	f.rental(unit("b", "available", model), now.Add(time.Hour), now.Add(2*time.Hour), "confirmed", f.client)
	returned := f.rental(unit("c", "available", model), now.Add(-5*time.Hour), now.Add(-4*time.Hour), "returned", f.client)
	f.exec("UPDATE equipment_bookings SET issued_at=starts_at,returned_at=ends_at WHERE id=$1", returned)
	base := "/bookings/my/timeline"
	f.check(f.request("GET", base, "", ""), 401, nil)
	f.check(f.request("GET", base, "instructor", ""), 403, nil)
	f.check(f.request("GET", base+"?limit=101", "client", ""), 400, nil)
	f.check(f.request("GET", base+"?view=wrong", "client", ""), 400, nil)
	type summary struct {
		Id                  int
		Kind, Title, Status string
		IssuedAt            *time.Time `json:"issued_at"`
		ReturnedAt          *time.Time `json:"returned_at"`
	}
	var result []summary
	f.check(f.request("GET", base, "client", ""), 200, &result)
	if len(result) != 2 || result[0].Kind != "equipment" || result[0].Title != "Skis" || result[1].Title != "Lesson" {
		t.Fatal(result)
	}
	second := result[1]
	f.check(f.request("GET", base+"?limit=1&offset=1", "client", ""), 200, &result)
	if len(result) != 1 || result[0] != second {
		t.Fatal(result)
	}
	f.check(f.request("GET", base+"?view=active", "client", ""), 200, &result)
	if len(result) != 2 || result[0].Id != active || result[0].IssuedAt == nil || result[0].Status != "issued" {
		t.Fatal(result)
	}
	f.check(f.request("GET", base+"?view=history", "client", ""), 200, &result)
	if len(result) != 2 || result[1].Id != returned || result[1].ReturnedAt == nil {
		t.Fatal(result)
	}
	f.check(f.request("GET", base+"?view=history", "other", ""), 200, &result)
	if result == nil || len(result) != 0 {
		t.Fatal(result)
	}
}

func TestAdminDashboard(t *testing.T) {
	f := setup(t)
	_, model, unit := f.equipment()
	now := time.Now().UTC().Truncate(time.Second)
	issuedUnit, secondUnit := unit("a", "available", model), unit("b", "available", model)
	unit("c", "maintenance", model)
	unit("d", "available", model)
	issued := f.rental(issuedUnit, now.Add(-3*time.Hour), now.Add(-2*time.Hour), "issued", f.client)
	next := f.rental(issuedUnit, now.Add(time.Hour), now.Add(2*time.Hour), "confirmed", f.other)
	for _, booking := range []int{issued, next} {
		f.exec("INSERT INTO equipment_booking_items(booking_id,equipment_unit_id,item_total_price) VALUES($1,$2,100)", booking, secondUnit)
	}
	f.rental(issuedUnit, now.Add(time.Hour), now.Add(2*time.Hour), "cancelled", f.other)
	f.booking(f.client, now.Add(-time.Hour), now.Add(time.Hour), "confirmed")
	f.booking(f.client, now.Add(2*time.Hour), now.Add(3*time.Hour), "confirmed")
	path := "/admin/dashboard"
	f.check(f.request("GET", path, "", ""), 401, nil)
	f.check(f.request("GET", path, "client", ""), 403, nil)
	f.check(f.request("GET", path, "instructor", ""), 403, nil)
	var result map[string]int
	f.check(f.request("GET", path, "admin", ""), 200, &result)
	for key, value := range map[string]int{"clients": 2, "active_instructors": 1, "current_lessons": 1, "upcoming_lessons": 1, "active_rentals": 1, "overdue_rentals": 1, "conflicting_bookings": 1, "total_units": 4, "issued_units": 2, "available_units": 1, "maintenance_units": 1} {
		if result[key] != value {
			t.Fatalf("%s: expected %d, got %d", key, value, result[key])
		}
	}
	f.check(f.request("PATCH", fmt.Sprintf("/admin/equipment-bookings/%d", issued), "admin", `{"status":"returned"}`), 200, nil)
	f.check(f.request("GET", path, "admin", ""), 200, &result)
	if result["active_rentals"] != 0 || result["issued_units"] != 0 || result["available_units"] != 3 || result["conflicting_bookings"] != 0 {
		t.Fatal(result)
	}
}

func TestIndependentLessonConstraints(t *testing.T) {
	f := setup(t)
	teacher := f.id("INSERT INTO users(name,email,phone,password_hash,role) VALUES('Second instructor','second@example.invalid','+70000000000','unused','instructor') RETURNING id")
	otherInstructor := f.id("INSERT INTO instructors(user_id,specialization,experience_years) VALUES($1,'ski',1) RETURNING id", teacher)
	now := time.Now().UTC().Truncate(time.Second)
	f.booking(f.client, now.Add(time.Hour), now.Add(2*time.Hour), "confirmed")
	for _, tc := range []struct {
		client, instructor int
		constraint         string
	}{
		{f.client, otherInstructor, "lesson_user_no_overlap"},
		{f.other, f.instructor, "lesson_no_overlap"},
	} {
		_, err := f.pool.Exec(f.ctx, "INSERT INTO lesson_bookings(user_id,instructor_id,service_id,starts_at,ends_at,status,total_price) VALUES($1,$2,$3,$4,$5,'confirmed',100)", tc.client, tc.instructor, f.service, now.Add(time.Hour), now.Add(2*time.Hour))
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.ConstraintName != tc.constraint {
			t.Fatalf("expected %s: %v", tc.constraint, err)
		}
	}
}

func TestReplacementAndAllocationRace(t *testing.T) {
	f := setup(t)
	_, model, unit := f.equipment()
	start := time.Now().UTC().Truncate(time.Second).Add(time.Hour)
	end := start.Add(time.Hour)
	old := unit("160", "maintenance", model)
	next := unit("160", "available", model)
	id := f.rental(old, start, end, "confirmed", f.client)
	results := make(chan int, 2)
	go func() {
		path := fmt.Sprintf("/admin/equipment-bookings/%d/replace-unit", id)
		results <- f.request("POST", path, "admin", fmt.Sprintf(`{"old_unit_id":%d,"new_unit_id":%d,"reason":"Замена"}`, old, next)).Code
	}()
	go func() {
		body := fmt.Sprintf(`{"starts_at":%q,"ends_at":%q,"items":[{"equipment_id":%d,"size":"160","quantity":1}]}`, start.Format(time.RFC3339), end.Format(time.RFC3339), model)
		results <- f.request("POST", "/equipment-bookings", "other", body).Code
	}()
	a, b := <-results, <-results
	if !(a == 409 && (b == 200 || b == 201) || b == 409 && (a == 200 || a == 201)) {
		t.Fatalf("expected one winner: %d %d", a, b)
	}
}

func TestEquipmentSetCompatibility(t *testing.T) {
	f := setup(t)
	category, model, unit := f.equipment()
	otherModel := f.id("INSERT INTO equipment(category_id,name,price_per_hour,sport_type) VALUES($1,'Snowboard',100,'snowboard') RETURNING id", category)
	unit("160", "available", otherModel)
	correctlyMatched := unit("160", "available", model)
	set := f.id("INSERT INTO equipment_sets(name,sport_type,age_group,price_per_hour,is_active) VALUES($1,'ski','adult',100,true) RETURNING id", fmt.Sprint("Set ", f.client))
	f.exec("INSERT INTO equipment_set_items(equipment_set_id,equipment_category_id,quantity) VALUES($1,$2,1)", set, category)
	start := time.Now().UTC().Truncate(time.Second).Add(time.Hour)
	body := fmt.Sprintf(`{"starts_at":%q,"ends_at":%q,"sets":[{"equipment_set_id":%d,"quantity":1,"sizes":[{"category_id":%d,"size":"160"}]}]}`, start.Format(time.RFC3339), start.Add(time.Hour).Format(time.RFC3339), set, category)
	var result struct{ Id int }
	f.check(f.request("POST", "/equipment-bookings", "client", body), 201, &result)
	if got := f.id("SELECT equipment_unit_id FROM equipment_booking_items WHERE booking_id=$1", result.Id); got != correctlyMatched {
		t.Fatal(got)
	}
}

func TestEmptyDashboard(t *testing.T) {
	pool := disposableDatabase(t)
	result, err := admin.NewPostgresRepository(pool).GetDashboard(context.Background())
	if err != nil || result != (admin.Dashboard{}) {
		t.Fatal(result, err)
	}
}

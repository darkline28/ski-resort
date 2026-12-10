package main

import (
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5/pgconn"
	"testing"
	"time"
)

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
	f.otherTeacher = f.id("INSERT INTO users(name,email,phone,password_hash,role) VALUES('Other instructor','other-teacher@example.invalid','+70000000000','unused','instructor') RETURNING id")
	f.exec("INSERT INTO instructors(user_id,specialization,experience_years) VALUES($1,'ski',1)", f.otherTeacher)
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
	f.check(f.request("PUT", path, "other-instructor", body(start)), 404, nil)
	f.check(f.request("DELETE", path, "other-instructor", ""), 404, nil)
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

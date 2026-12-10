package main

import (
	"context"
	"fmt"
	"github.com/darkline28/ski-resort/backend/internal/admin"
	"testing"
	"time"
)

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

func TestEmptyDashboard(t *testing.T) {
	pool := disposableDatabase(t)
	result, err := admin.NewPostgresRepository(pool).GetDashboard(context.Background())
	if err != nil || result != (admin.Dashboard{}) {
		t.Fatal(result, err)
	}
}

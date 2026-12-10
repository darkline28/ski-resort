package main

import (
	"fmt"
	"github.com/darkline28/ski-resort/backend/internal/admin"
	"net/http/httptest"
	"testing"
	"time"
)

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

func TestReservedEquipmentEdits(t *testing.T) {
	f := setup(t)
	category, model, unit := f.equipment()
	f.exec("UPDATE equipment_categories SET code='boots' WHERE id=$1", category)
	id := unit("160", "available", model)
	start := time.Now().Add(time.Hour)
	booking := f.rental(id, start, start.Add(time.Hour), "confirmed", f.client)
	set := f.id("INSERT INTO equipment_sets(name,sport_type,age_group,price_per_hour,is_active) VALUES($1,'ski','adult',100,true) RETURNING id", fmt.Sprint("Set ", f.client))
	f.exec("INSERT INTO equipment_set_items(equipment_set_id,equipment_category_id,quantity) VALUES($1,$2,1)", set, category)
	booked := f.id("INSERT INTO booked_equipment_sets(booking_id,equipment_set_id,total_price) VALUES($1,$2,100) RETURNING id", booking, set)
	f.exec("UPDATE equipment_booking_items SET booked_set_id=$2,item_total_price=NULL WHERE booking_id=$1", booking, booked)
	modelPath := fmt.Sprintf("/admin/equipment/%d", model)
	unitPath := fmt.Sprintf("/admin/equipment/units/%d", id)
	setPath := fmt.Sprintf("/admin/equipment/sets/%d", set)
	f.check(f.request("PATCH", modelPath, "admin", `{"sport_type":"snowboard"}`), 409, nil)
	otherCategory := f.id("INSERT INTO equipment_categories(name,code) VALUES('Another category','ski') RETURNING id")
	f.check(f.request("PATCH", modelPath, "admin", fmt.Sprintf(`{"category_id":%d,"sport_type":"ski"}`, otherCategory)), 409, nil)
	f.check(f.request("PATCH", modelPath, "admin", `{"name":"Renamed"}`), 200, nil)
	f.check(f.request("PATCH", unitPath, "admin", `{"size":"165"}`), 409, nil)
	f.check(f.request("PATCH", unitPath, "admin", `{"status":"written_off"}`), 409, nil)
	f.check(f.request("PATCH", unitPath, "admin", `{"size":"160","status":"available"}`), 200, nil)
	f.check(f.request("PATCH", setPath, "admin", `{"sport_type":"snowboard"}`), 409, nil)
	f.check(f.request("PATCH", setPath, "admin", fmt.Sprintf(`{"items":[{"category_id":%d,"quantity":2}]}`, category)), 409, nil)
	f.check(f.request("PATCH", setPath, "admin", fmt.Sprintf(`{"items":[{"category_id":%d,"quantity":1}],"price_per_hour":200}`, category)), 200, nil)
	f.check(f.request("PATCH", fmt.Sprintf("/admin/equipment-bookings/%d", booking), "admin", `{"status":"cancelled"}`), 200, nil)
	f.check(f.request("PATCH", unitPath, "admin", `{"size":"165","status":"written_off"}`), 200, nil)
	f.check(f.request("PATCH", modelPath, "admin", `{"sport_type":"snowboard"}`), 200, nil)
}

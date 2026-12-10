package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/darkline28/ski-resort/backend/internal/admin"
	adminapi "github.com/darkline28/ski-resort/backend/internal/admin/api"
	"github.com/darkline28/ski-resort/backend/internal/middleware"
	"github.com/darkline28/ski-resort/backend/internal/rental"
	rentalapi "github.com/darkline28/ski-resort/backend/internal/rental/api"
	"github.com/golang-jwt/jwt/v5"
)

func TestRentalVerification(t *testing.T) {
	ctx := context.Background()
	pool := disposableDatabase(t)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	id := func(sql string, args ...any) int {
		t.Helper()
		var id int
		if err := pool.QueryRow(ctx, sql, args...).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	client := id("INSERT INTO users (name, email, phone, password_hash, role) VALUES ('Test', 'rentals@example.invalid', '0', 'x', 'client') RETURNING id")
	otherClient := id("INSERT INTO users (name, email, phone, password_hash, role) VALUES ('Other', 'other@example.invalid', '0', 'x', 'client') RETURNING id")
	if _, err := pool.Exec(ctx, "INSERT INTO equipment_categories (name,code) VALUES ('Testing','test')"); err != nil {
		t.Fatal(err)
	}
	model := id("INSERT INTO equipment (category_id, name, price_per_hour, sport_type) SELECT id, 'Rental test', 100, 'universal' FROM equipment_categories LIMIT 1 RETURNING id")
	unit := func(inventory, size, status string) int {
		return id("INSERT INTO equipment_units (equipment_id, inventory_number, size, status) VALUES ($1, $2, $3, $4) RETURNING id", model, inventory, size, status)
	}
	overdueUnit := unit("RENT-TEST-1", "M", "available")
	freeUnit := unit("RENT-TEST-2", "M", "available")
	currentUnit := unit("RENT-TEST-3", "L", "available")
	unit("RENT-TEST-4", "L", "maintenance")
	unit("RENT-TEST-5", "S", "available")
	now := time.Now().UTC().Truncate(time.Second)
	booking := func(unitID int, startsAt, endsAt time.Time, status string) int {
		bookingID := id("INSERT INTO equipment_bookings (user_id, starts_at, ends_at, status, total_price) VALUES ($1, $2, $3, $4, 100) RETURNING id", client, startsAt, endsAt, status)
		exec("INSERT INTO equipment_booking_items (booking_id, equipment_unit_id, item_total_price) VALUES ($1, $2, 100)", bookingID, unitID)
		return bookingID
	}

	adminRepo := admin.NewPostgresRepository(pool)
	adminHandler := admin.NewHandler(admin.NewService(adminRepo))
	rentalHandler := rental.NewHandler(rental.NewService(rental.NewPostgresRepository(pool)))
	mux := http.NewServeMux()
	adminapi.HandlerFromMux(adminapi.NewStrictHandler(adminHandler, nil), mux)
	rentalapi.HandlerFromMux(rentalapi.NewStrictHandler(rentalHandler, nil), mux)
	secret := []byte("only-for-the-private-rental-integration-test")
	handler := middleware.AuthMiddleware(secret, mux)
	tokens := map[string]string{}
	for _, name := range []string{"client", "other", "instructor", "admin"} {
		role, userID := name, client
		if name == "other" {
			role, userID = "client", otherClient
		}
		claims := middleware.Claims{Role: role, RegisteredClaims: jwt.RegisteredClaims{Subject: fmt.Sprint(userID), ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour))}}
		token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(secret)
		if err != nil {
			t.Fatal(err)
		}
		tokens[name] = token
	}
	request := func(method, path, role, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if role != "" {
			req.Header.Set("Authorization", "Bearer "+tokens[role])
		}
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		resp := httptest.NewRecorder()
		handler.ServeHTTP(resp, req)
		return resp
	}
	require := func(resp *httptest.ResponseRecorder, status int, dest any) {
		t.Helper()
		if resp.Code != status {
			t.Fatalf("want HTTP %d, received %d %s", status, resp.Code, resp.Body)
		}
		if dest != nil {
			if err := json.Unmarshal(resp.Body.Bytes(), dest); err != nil {
				t.Fatal(err)
			}
		}
	}
	const overduePath = "/admin/equipment-bookings/overdue"
	const conflictPath = "/admin/equipment-bookings/conflicts"
	t.Run("access control and empty lists", func(t *testing.T) {
		for _, path := range []string{overduePath, conflictPath} {
			for role, expected := range map[string]int{"": 401, "client": 403, "instructor": 403, "admin": 200} {
				resp := request("GET", path, role, "")
				require(resp, expected, nil)
				if role == "admin" && strings.TrimSpace(resp.Body.String()) != "[]" {
					t.Fatalf("expected empty array: %s", resp.Body)
				}
			}
		}
	})
	issued := booking(overdueUnit, now.Add(-3*time.Hour), now.Add(-time.Hour), "issued")
	blocked := booking(overdueUnit, now.Add(-30*time.Minute), now.Add(30*time.Minute), "confirmed")
	pending := booking(overdueUnit, now.Add(time.Hour), now.Add(2*time.Hour), "pending")
	booking(overdueUnit, now.Add(2*time.Hour), now.Add(3*time.Hour), "cancelled")
	booking(overdueUnit, now.Add(3*time.Hour), now.Add(4*time.Hour), "returned")
	booking(overdueUnit, now.Add(-time.Hour), now.Add(-40*time.Minute), "confirmed")
	booking(freeUnit, now.Add(time.Hour), now.Add(2*time.Hour), "confirmed")
	currentEnd := now.Add(3 * time.Hour)
	current := booking(currentUnit, now.Add(-time.Hour), currentEnd, "issued")
	t.Run("overdue, same unit, status, time and return", func(t *testing.T) {
		futureStart, futureEnd := now.Add(8*time.Hour), now.Add(9*time.Hour)
		path := fmt.Sprintf("/equipment/availability?equipment_id=%d&starts_at=%s&ends_at=%s", model, futureStart.Format(time.RFC3339), futureEnd.Format(time.RFC3339))
		assertAvailability := func(want int) {
			t.Helper()
			var availability []rentalapi.EquipmentAvailability
			require(request("GET", path, "", ""), 200, &availability)
			for _, row := range availability {
				if row.Size == "M" && row.AvailableQuantity == want {
					return
				}
			}
			t.Fatalf("want %d units of size M: %+v", want, availability)
		}
		createBody := fmt.Sprintf("{\"starts_at\":%q,\"ends_at\":%q,\"items\":[{\"equipment_id\":%d,\"size\":\"M\",\"quantity\":2}]}", futureStart.Format(time.RFC3339), futureEnd.Format(time.RFC3339), model)
		assertAvailability(1)
		require(request("POST", "/equipment-bookings", "client", createBody), 409, nil)
		require(request("GET", fmt.Sprintf("/admin/equipment-bookings/%d", issued), "admin", ""), 200, nil)
		var overdue []adminapi.AdminEquipmentRental
		require(request("GET", overduePath, "admin", ""), 200, &overdue)
		if len(overdue) != 1 || overdue[0].Id != issued || overdue[0].IssuedAt != nil {
			t.Fatalf("unexpected overdue: %+v", overdue)
		}
		var conflicts []adminapi.AdminRentalConflict
		require(request("GET", conflictPath, "admin", ""), 200, &conflicts)
		if len(conflicts) != 2 || conflicts[0].BlockedBookingId != blocked || conflicts[1].BlockedBookingId != pending {
			t.Fatalf("unexpected conflicts: %+v", conflicts)
		}
		for _, conflict := range conflicts {
			if conflict.EquipmentUnitId != overdueUnit || conflict.IssuedBookingId != issued || !conflict.IsOverdue {
				t.Fatalf("unexpected conflict: %+v", conflict)
			}
		}
		patch := func(bookingID int, status string) *httptest.ResponseRecorder {
			return request("PATCH", fmt.Sprintf("/admin/equipment-bookings/%d", bookingID), "admin", fmt.Sprintf("{\"status\":%q}", status))
		}
		require(patch(blocked, "issued"), 409, nil)
		require(patch(pending, "confirmed"), 409, nil)
		var returned adminapi.AdminEquipmentRental
		require(patch(issued, "returned"), 200, &returned)
		if returned.ReturnedAt == nil {
			t.Fatal("return timestamp missing")
		}
		require(request("GET", overduePath, "admin", ""), 200, &overdue)
		require(request("GET", conflictPath, "admin", ""), 200, &conflicts)
		if len(overdue) != 0 || len(conflicts) != 0 {
			t.Fatalf("return did not clear reports: %+v %+v", overdue, conflicts)
		}
		assertAvailability(2)
		require(request("POST", "/equipment-bookings", "client", createBody), 201, nil)
		var issuedAgain adminapi.AdminEquipmentRental
		require(patch(blocked, "issued"), 200, &issuedAgain)
		if issuedAgain.IssuedAt == nil {
			t.Fatal("issue timestamp missing")
		}
	})
	createBody := func(size string, start time.Time) string {
		return fmt.Sprintf("{\"starts_at\":%q,\"ends_at\":%q,\"items\":[{\"equipment_id\":%d,\"size\":%q,\"quantity\":1}]}", start.Format(time.RFC3339), start.Add(time.Hour).Format(time.RFC3339), model, size)
	}
	t.Run("availability matches allocation and prefers physically free unit", func(t *testing.T) {
		for _, check := range []struct {
			start time.Time
			count int
			code  int
		}{{currentEnd.Add(-time.Hour), 0, 409}, {currentEnd, 1, 201}} {
			path := fmt.Sprintf("/equipment/availability?equipment_id=%d&starts_at=%s&ends_at=%s", model, check.start.Format(time.RFC3339), check.start.Add(time.Hour).Format(time.RFC3339))
			var availability []rentalapi.EquipmentAvailability
			require(request("GET", path, "", ""), 200, &availability)
			found := false
			for _, row := range availability {
				if row.Size == "L" {
					found = true
					if row.AvailableQuantity != check.count {
						t.Fatalf("size L: wanted %d, got %d", check.count, row.AvailableQuantity)
					}
				}
			}
			if !found {
				t.Fatal("size L missing from availability")
			}
			require(request("POST", "/equipment-bookings", "client", createBody("L", check.start)), check.code, nil)
		}
		var rental rentalapi.EquipmentRental
		require(request("POST", "/equipment-bookings", "client", createBody("M", now.Add(5*time.Hour))), 201, &rental)
		allocated := id("SELECT equipment_unit_id FROM equipment_booking_items WHERE booking_id = $1", rental.Id)
		if allocated != freeUnit {
			t.Fatalf("allocated %d, expected free %d", allocated, freeUnit)
		}
		path := fmt.Sprintf("/equipment-bookings/%d/cancel", rental.Id)
		require(request("PATCH", path, "other", ""), 403, nil)
		require(request("PATCH", path, "client", ""), 200, &rental)
		if rental.Status != "cancelled" {
			t.Fatalf("unexpected cancelled booking: %+v", rental)
		}
		require(request("PATCH", path, "client", ""), 409, nil)
		require(request("PATCH", "/equipment-bookings/99999999/cancel", "client", ""), 404, nil)
	})
	t.Run("overlap from old data is reported before overdue", func(t *testing.T) {
		legacy := booking(currentUnit, now.Add(150*time.Minute), now.Add(210*time.Minute), "confirmed")
		var conflicts []adminapi.AdminRentalConflict
		require(request("GET", conflictPath, "admin", ""), 200, &conflicts)
		if len(conflicts) != 1 || conflicts[0].BlockedBookingId != legacy || conflicts[0].IssuedBookingId != current || conflicts[0].IsOverdue {
			t.Fatalf("unexpected conflicts: %+v", conflicts)
		}
	})
	t.Run("concurrent allocation cannot double book", func(t *testing.T) {
		var wg sync.WaitGroup
		results := make(chan int, 2)
		for range 2 {
			wg.Go(func() {
				results <- request("POST", "/equipment-bookings", "client", createBody("S", now.Add(4*time.Hour))).Code
			})
		}
		wg.Wait()
		close(results)
		counts := map[int]int{}
		for result := range results {
			counts[result]++
		}
		if counts[201] != 1 || counts[409] != 1 {
			t.Fatalf("expected 201 and 409, got %+v", counts)
		}
	})
}

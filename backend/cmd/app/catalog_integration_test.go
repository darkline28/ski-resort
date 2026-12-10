package main

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/darkline28/ski-resort/backend/internal/catalog"
	catalogapi "github.com/darkline28/ski-resort/backend/internal/catalog/api"
)

func TestPublicEquipmentSportType(t *testing.T) {
	pool := disposableDatabase(t)
	repo := catalog.NewPostgresRepository(pool)
	handler := catalogapi.NewStrictHandler(catalog.NewHandler(catalog.NewEquipmentService(repo)), nil)
	f := &fixture{t: t, ctx: context.Background(), pool: pool, handler: catalogapi.Handler(handler)}

	category := f.id("INSERT INTO equipment_categories(name,code) VALUES('Boots','boots') RETURNING id")
	sportTypes := []string{"ski", "snowboard", "universal"}
	models := make(map[int]string, len(sportTypes))
	for _, sportType := range sportTypes {
		id := f.id("INSERT INTO equipment(category_id,name,price_per_hour,sport_type) VALUES($1,$2,100,$3) RETURNING id", category, sportType+" boots", sportType)
		models[id] = sportType
	}

	type equipmentResponse struct {
		ID        int    `json:"id"`
		SportType string `json:"sport_type"`
	}

	var items []equipmentResponse
	f.check(f.request(http.MethodGet, "/equipment", "", ""), http.StatusOK, &items)
	actual := make(map[int]string, len(items))
	for _, item := range items {
		actual[item.ID] = item.SportType
	}
	if len(items) != len(models) || len(actual) != len(models) {
		t.Errorf("GET /equipment: got %d distinct models in %d items, want %d", len(actual), len(items), len(models))
	}
	for id, want := range models {
		if got := actual[id]; got != want {
			t.Errorf("GET /equipment: model %d has sport_type %q, want %q", id, got, want)
		}

		var item equipmentResponse
		f.check(f.request(http.MethodGet, fmt.Sprintf("/equipment/%d", id), "", ""), http.StatusOK, &item)
		if item.ID != id || item.SportType != want {
			t.Errorf("GET /equipment/%d: got id=%d, sport_type=%q, want sport_type=%q", id, item.ID, item.SportType, want)
		}
	}
}

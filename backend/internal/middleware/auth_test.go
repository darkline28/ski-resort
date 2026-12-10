package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestAuthMiddleware(t *testing.T) {
	secret := []byte("only-for-local-middleware-tests")
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, _ := UserIDFromContext(r.Context())
		role, _ := RoleFromContext(r.Context())
		if id != 7 || role == "" {
			t.Error("valid identity missing from context")
		}
		w.WriteHeader(http.StatusNoContent)
	})
	handler := AuthMiddleware(secret, next)
	for _, tc := range []struct {
		name, role, subject string
		expired             bool
		want                int
	}{
		{"client", "client", "7", false, 204},
		{"instructor", "instructor", "7", false, 204},
		{"admin", "admin", "7", false, 204},
		{"unknown role", "unknown", "7", false, 401},
		{"invalid subject", "admin", "0", false, 401},
		{"expired", "admin", "7", true, 401},
		{"missing", "", "", false, 401},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/admin/dashboard", nil)
			if tc.role != "" {
				expiry := time.Now().Add(time.Hour)
				if tc.expired {
					expiry = time.Now().Add(-time.Hour)
				}
				claims := Claims{Role: tc.role, RegisteredClaims: jwt.RegisteredClaims{Subject: tc.subject, ExpiresAt: jwt.NewNumericDate(expiry)}}
				signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(secret)
				if err != nil {
					t.Fatal(err)
				}
				req.Header.Set("Authorization", "Bearer "+signed)
			}
			resp := httptest.NewRecorder()
			handler.ServeHTTP(resp, req)
			if resp.Code != tc.want {
				t.Fatalf("got %d, want %d", resp.Code, tc.want)
			}
		})
	}
}

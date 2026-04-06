package middleware

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestAPIKeyAuth(t *testing.T) {
	os.Setenv("API_KEY", "secret")
	
	handler := APIKeyAuth(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	t.Run("Valid Key", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set("X-API-Key", "secret")
		res := httptest.NewRecorder()
		
		handler.ServeHTTP(res, req)
		
		if res.Code != http.StatusOK {
			t.Errorf("Expected 200 OK, got %d", res.Code)
		}
	})

	t.Run("Invalid Key", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set("X-API-Key", "wrong")
		res := httptest.NewRecorder()
		
		handler.ServeHTTP(res, req)
		
		if res.Code != http.StatusUnauthorized {
			t.Errorf("Expected 401 Unauthorized, got %d", res.Code)
		}
	})

	t.Run("Missing Key", func(t *testing.T) {
		req := httptest.NewRequest("GET", "/", nil)
		res := httptest.NewRecorder()
		
		handler.ServeHTTP(res, req)
		
		if res.Code != http.StatusUnauthorized {
			t.Errorf("Expected 401 Unauthorized, got %d", res.Code)
		}
	})
}

package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func TestAuthMiddleware(t *testing.T) {
	const secret = "middleware-test-key"
	const userID int64 = 9007199254740993
	t.Setenv("JWT_SECRET", secret)

	router := gin.New()
	router.GET("/protected", AuthMiddleware(), func(c *gin.Context) {
		if got := c.GetInt64("user_id"); got != userID {
			t.Errorf("context user ID = %d, want %d", got, userID)
		}
		c.Status(http.StatusNoContent)
	})

	now := time.Now()
	valid := jwt.MapClaims{"user_id": userID, "exp": now.Add(time.Hour).Unix()}
	sign := func(method jwt.SigningMethod, claims jwt.MapClaims, key string) string {
		t.Helper()
		token, err := jwt.NewWithClaims(method, claims).SignedString([]byte(key))
		if err != nil {
			t.Fatal(err)
		}
		return "Bearer " + token
	}

	tests := []struct {
		name   string
		header string
		want   int
	}{
		{"valid", sign(jwt.SigningMethodHS256, valid, secret), http.StatusNoContent},
		{"missing header", "", http.StatusUnauthorized},
		{"wrong scheme", "Basic placeholder", http.StatusUnauthorized},
		{"wrong algorithm", sign(jwt.SigningMethodHS384, valid, secret), http.StatusUnauthorized},
		{"wrong signature", sign(jwt.SigningMethodHS256, valid, "other-test-key"), http.StatusUnauthorized},
		{"expired", sign(jwt.SigningMethodHS256, jwt.MapClaims{"user_id": userID, "exp": now.Add(-time.Hour).Unix()}, secret), http.StatusUnauthorized},
		{"missing expiration", sign(jwt.SigningMethodHS256, jwt.MapClaims{"user_id": userID}, secret), http.StatusUnauthorized},
		{"missing ID", sign(jwt.SigningMethodHS256, jwt.MapClaims{"exp": valid["exp"]}, secret), http.StatusUnauthorized},
		{"fractional ID", sign(jwt.SigningMethodHS256, jwt.MapClaims{"user_id": 1.5, "exp": valid["exp"]}, secret), http.StatusUnauthorized},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/protected", nil)
			req.Header.Set("Authorization", tc.header)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Errorf("status = %d, want %d", rec.Code, tc.want)
			}
		})
	}
}

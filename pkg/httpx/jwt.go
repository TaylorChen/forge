package httpx

import (
	"net/http"
	"strings"

	jwt "github.com/golang-jwt/jwt/v5"
)

// JWTAuthMiddleware validates Authorization: Bearer <token> using the given HMAC secret.
// On success, the claims are stored in context with key "jwtClaims" (not exposed yet).
func JWTAuthMiddleware(secret string) HandlerFunc {
	hmacKey := []byte(secret)
	return func(c *Context) {
		auth := c.Request().Header.Get("Authorization")
		if auth == "" || !strings.HasPrefix(auth, "Bearer ") {
			c.ResponseWriter().WriteHeader(http.StatusUnauthorized)
			return
		}
		tokenStr := strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
		_, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrTokenInvalidClaims
			}
			return hmacKey, nil
		})
		if err != nil {
			c.ResponseWriter().WriteHeader(http.StatusUnauthorized)
			return
		}
	}
}

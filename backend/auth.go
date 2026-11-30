package main

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var jwtSecret []byte

func initJWT() {
	jwtSecret = []byte(env("JWT_SECRET", "change-this-secret"))
}

func getJWTSecret() []byte {
	if len(jwtSecret) == 0 {
		initJWT()
	}
	return jwtSecret
}

type ctxKey string

const userKey ctxKey = "user"

type Claims struct {
	UserID    int    `json:"uid"`
	Role      string `json:"role"`
	StudentID int    `json:"sid"`
	jwt.RegisteredClaims
}

func hashPassword(p string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(p), 10)
	return string(b), err
}

func checkPassword(hash, p string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(p)) == nil
}

func makeToken(u User) (string, error) {
	c := Claims{
		UserID:    u.ID,
		Role:      u.Role,
		StudentID: u.StudentID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(getJWTSecret())
}

// auth wraps a handler: requires a valid JWT and (optionally) one of the roles.
func auth(next http.HandlerFunc, roles ...string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		h := r.Header.Get("Authorization")
		if !strings.HasPrefix(h, "Bearer ") {
			httpErr(w, 401, "missing token")
			return
		}
		c := &Claims{}
		t, err := jwt.ParseWithClaims(strings.TrimPrefix(h, "Bearer "), c, func(t *jwt.Token) (any, error) {
			return getJWTSecret(), nil
		})
		if err != nil || !t.Valid {
			httpErr(w, 401, "invalid or expired token")
			return
		}
		if len(roles) > 0 {
			ok := false
			for _, x := range roles {
				if x == c.Role {
					ok = true
				}
			}
			if !ok {
				httpErr(w, 403, "forbidden")
				return
			}
		}
		next(w, r.WithContext(context.WithValue(r.Context(), userKey, c)))
	}
}

func claims(r *http.Request) *Claims { return r.Context().Value(userKey).(*Claims) }

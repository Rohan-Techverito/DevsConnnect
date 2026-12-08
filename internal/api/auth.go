package api

import (
	"errors"
	"net/http"

	"github.com/golang-jwt/jwt/v5"

	"devsconnect/internal/store"
)

// signToken issues the same HS256 token shape as the Node service. The user's
// password hash is deliberately left out of the claims.
func (a *API) signToken(u *store.User) (string, error) {
	if len(a.secret) == 0 {
		return "", errors.New("secretOrPrivateKey must have a value")
	}
	claims := jwt.MapClaims{
		"result": map[string]any{
			"id":          u.ID,
			"mobileNo":    u.MobileNo,
			"name":        u.Name,
			"email":       u.Email,
			"collegeName": u.CollegeName,
			"created_At":  u.CreatedAt.UTC().Format("2006-01-02T15:04:05.000Z"),
		},
		"iat": jwt.NewNumericDate(nowFunc()).Unix(),
		"exp": jwt.NewNumericDate(nowFunc().Add(tokenTTL)).Unix(),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(a.secret)
}

func (a *API) verifyToken(raw string) bool {
	if raw == "" || len(a.secret) == 0 {
		return false
	}
	token, err := jwt.Parse(raw, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("unexpected signing method")
		}
		return a.secret, nil
	}, jwt.WithValidMethods([]string{"HS256"}))
	return err == nil && token.Valid
}

// userAuth mirrors the protected-route probe: a valid raw token answers
// {"ok":true}; the original hung on invalid tokens, so this returns 401.
func (a *API) userAuth(w http.ResponseWriter, r *http.Request) {
	if !a.verifyToken(r.Header.Get("Authorization")) {
		writeJSON(w, http.StatusUnauthorized, apiMessage(http.StatusUnauthorized, "Unauthorized"))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

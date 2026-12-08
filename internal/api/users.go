package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const tokenTTL = 7 * 24 * time.Hour

// nowFunc is replaceable in tests.
var nowFunc = time.Now

type registerRequest struct {
	MobileNo    string `json:"mobileNo"`
	Name        string `json:"name"`
	Password    string `json:"password"`
	Email       string `json:"email"`
	CollegeName string `json:"collegeName"`
}

func decodeJSON(r *http.Request, dst any) error {
	return json.NewDecoder(r.Body).Decode(dst)
}

func (a *API) register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, apiMessage(http.StatusBadRequest, "invalid JSON body"))
		return
	}
	ctx := r.Context()

	existing, err := a.store.FindUserByEmail(ctx, req.Email)
	if err != nil {
		writeJSON(w, http.StatusOK, apiError(500, "internal server error", err))
		return
	}
	if existing != nil {
		writeJSON(w, http.StatusOK, apiMessage("400", "User already registered with this email or registration no "))
		return
	}
	if len(req.Password) < 6 {
		writeJSON(w, http.StatusOK, apiMessage(400, "Password Length must be greater than 6"))
		return
	}
	password := req.Password
	if len(password) > 72 {
		// bcrypt only uses the first 72 bytes, which is also what the Node
		// binding did without complaining.
		password = password[:72]
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), 10)
	if err != nil {
		writeJSON(w, http.StatusOK, apiError(500, "internal server error", err))
		return
	}
	if _, err := a.store.CreateUser(ctx, req.MobileNo, req.Name, req.Email, string(hashed), strings.ToUpper(req.CollegeName)); err != nil {
		writeJSON(w, http.StatusOK, apiError(500, "internal server error", err))
		return
	}
	writeJSON(w, http.StatusOK, apiMessage("200", "User registered successfully"))
}

func (a *API) login(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	q := r.URL.Query()

	if !q.Has("email") {
		// The original dereferenced the missing query value before its try block.
		writeJSON(w, http.StatusOK, apiError(400, "login failed server error",
			errText("Cannot read properties of undefined (reading 'toString')")))
		return
	}
	email := q.Get("email")

	user, err := a.store.FindUserByEmail(ctx, email)
	if err != nil {
		writeJSON(w, http.StatusOK, apiError(400, "login failed server error", err))
		return
	}
	if user == nil {
		writeJSON(w, http.StatusOK, apiMessage(400, "user not found, please register to login"))
		return
	}

	token, err := a.signToken(user)
	if err != nil {
		writeJSON(w, http.StatusOK, apiError(400, "login failed server error", err))
		return
	}
	if !q.Has("password") {
		// bcrypt rejected the undefined password with this exact message.
		writeJSON(w, http.StatusOK, apiError(400, "login failed server error",
			errText("data and hash arguments required")))
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(q.Get("password"))) != nil {
		writeJSON(w, http.StatusOK, apiMessage(400, "Invalid credentials"))
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"status":  200,
		"message": "Login Successful",
		"token":   token,
		"userData": userDataJSON{
			ID:          user.ID,
			Name:        user.Name,
			Email:       user.Email,
			CollegeName: user.CollegeName,
		},
	})
}

// errText is a tiny error type for compatibility messages.
type errText string

func (e errText) Error() string { return string(e) }

package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"time"
)

// jsTime renders timestamps the way Prisma's JSON serialiser does: UTC with
// millisecond precision.
type jsTime time.Time

func (t jsTime) MarshalJSON() ([]byte, error) {
	return []byte(`"` + time.Time(t).UTC().Format("2006-01-02T15:04:05.000Z") + `"`), nil
}

// writeJSON mirrors Express' res.json: status is whatever the handler sets and
// the body is compact JSON with an explicit charset.
func writeJSON(w http.ResponseWriter, status int, body any) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(body); err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(bytes.TrimRight(buf.Bytes(), "\n"))
}

// apiMessage is the common envelope: application errors travel in the body,
// usually with HTTP 200.
func apiMessage(status any, message string) map[string]any {
	return map[string]any{"status": status, "message": message}
}

func apiError(status any, message string, err error) map[string]any {
	body := apiMessage(status, message)
	body["error"] = err.Error()
	return body
}

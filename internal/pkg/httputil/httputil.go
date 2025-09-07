package httputil

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
)

func Clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func AtoiDefault(s string, def int) int {
	if v, err := strconv.Atoi(s); err == nil {
		return v
	}
	return def
}

func WriteInternalError(w http.ResponseWriter, err error) {
	WriteError(w, http.StatusInternalServerError, err)
}

func WriteError(w http.ResponseWriter, code int, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}

func WriteJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func EncodeCursor(createdAt int64, id int64) string {
	raw := strconv.FormatInt(createdAt, 10) + ":" + strconv.FormatInt(id, 10)
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

func DecodeCursor(cur string) (createdAt int64, id int64, err error) {
	b, e := base64.RawURLEncoding.DecodeString(cur)
	if e != nil {
		return 0, 0, e
	}
	parts := strings.SplitN(string(b), ":", 2)
	if len(parts) != 2 {
		return 0, 0, errors.New("invalid cursor")
	}
	ca, e1 := strconv.ParseInt(parts[0], 10, 64)
	ii, e2 := strconv.ParseInt(parts[1], 10, 64)
	if e1 != nil || e2 != nil {
		return 0, 0, errors.New("invalid cursor values")
	}
	return ca, ii, nil
}

func AddLink(w http.ResponseWriter, r *http.Request, params map[string]string, rel string) {
	u := *r.URL
	q := u.Query()
	for k, v := range params {
		q.Set(k, v)
	}
	u.RawQuery = q.Encode()
	link := "<" + u.String() + `>; rel="` + rel + `"`
	if prev := w.Header().Get("Link"); prev != "" {
		w.Header().Set("Link", prev+", "+link)
	} else {
		w.Header().Set("Link", link)
	}
}

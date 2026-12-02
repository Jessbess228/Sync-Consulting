package cms

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

const maxBody = 10 << 20

// Using the CMS URLs the frontend currently calls. Don't rename these —
// jessicaberry.info forwards /cms-api and /website-builder
// to this process, so the paths have to match what that proxy already expects.
func Mount(router *http.ServeMux, config Config) {
	api := &api{config: config}
	router.HandleFunc("POST /cms-api/login", api.login)
	router.HandleFunc("GET /cms-api/session", api.session)
	router.HandleFunc("GET /cms-api/public-layout", api.publicLayout)
	router.HandleFunc("PUT /cms-api/layout", api.putLayout)
	router.HandleFunc("POST /cms-api/bookings", api.book)
	router.HandleFunc("GET /website-builder/layout.json", api.publicLayout)
}

type api struct {
	config Config
}

// Validate password, Add login cookie on success, POST /cms-api/login: { "password": "..." }
func (api *api) login(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Password string `json:"password"`
	}
	if !decodeJSON(w, r, maxBody, &body) {
		return
	}
	if !passwordOK(api.config, body.Password) {
		writeError(w, http.StatusUnauthorized, "Invalid password")
		return
	}
	setSession(w, api.config)
	w.WriteHeader(http.StatusNoContent)
}

// The editor asks this on load: “am I still logged in?” 204 yes, 401 no.
func (api *api) session(w http.ResponseWriter, r *http.Request) {
	if signedIn(api.config, r) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	w.WriteHeader(http.StatusUnauthorized)
}

// Provides the saved layout JSON read only.
func (api *api) publicLayout(w http.ResponseWriter, _ *http.Request) {
	status, body := readLayout(api.config.LayoutPath)
	writeJSON(w, status, body)
}

// Provides the saved layout JSON and writes.
func (api *api) putLayout(w http.ResponseWriter, r *http.Request) {
	if !signedIn(api.config, r) {
		writeError(w, http.StatusUnauthorized, "Sign in required")
		return
	}

	var raw json.RawMessage
	if !decodeJSON(w, r, maxBody, &raw) {
		return
	}
	if err := saveLayout(api.config.LayoutPath, raw); err != nil {
		if err == errInvalidLayout {
			writeError(w, http.StatusBadRequest, "Invalid layout")
			return
		}
		log.Printf("save layout: %v", err)
		writeError(w, http.StatusInternalServerError, "Could not save layout")
		return
	}

	var body any
	_ = json.Unmarshal(raw, &body)
	writeJSON(w, http.StatusOK, body)
}

// Someone submitted the booking form. Check they gave a name and a way to
// reach them, then email it. The inbox is the only record — we don't save a file.
func (api *api) book(w http.ResponseWriter, r *http.Request) {
	var form struct {
		Name, Email, Phone, Message string
		Txt, Call                   bool
	}
	if !decodeJSON(w, r, 1<<20, &form) {
		return
	}

	name := strings.TrimSpace(form.Name)
	email := strings.TrimSpace(form.Email)
	phone := strings.TrimSpace(form.Phone)
	if name == "" || (email == "" && phone == "") {
		writeError(w, http.StatusBadRequest, "Name and an email or phone number are required")
		return
	}

	booking := Booking{
		Name:    name,
		Email:   email,
		Phone:   phone,
		Message: strings.TrimSpace(form.Message),
		Txt:     form.Txt,
		Call:    form.Call,
	}
	if err := sendBookingEmail(api.config, booking); err != nil {
		log.Printf("booking email: %v", err)
		writeError(w, http.StatusBadGateway, "Could not send booking email")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]bool{"ok": true})
}

// Parse the request body as JSON. Cap the size so a huge post can't blow up memory.
func decodeJSON(w http.ResponseWriter, r *http.Request, limit int64, dest any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, limit)
	if err := json.NewDecoder(r.Body).Decode(dest); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid JSON")
		return false
	}
	return true
}

// Send an error in the json format: {"error": "..."}.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// Write a JSON response. Everything that talks JSON goes through here.
func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if body != nil {
		_ = json.NewEncoder(w).Encode(body)
	}
}

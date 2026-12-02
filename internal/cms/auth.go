package cms

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
)

const cookieName = "sc_cms"

// check password
func passwordOK(config Config, typed string) bool {
	if config.Password == "" || typed == "" {
		return false
	}
	got := sha256.Sum256([]byte(typed))
	want := sha256.Sum256([]byte(config.Password))
	return subtle.ConstantTimeCompare(got[:], want[:]) == 1
}

// The value we put in the login cookie as a hash of the password
func sessionValue(config Config) string {
	sum := sha256.Sum256([]byte("cms:" + config.Password))
	return hex.EncodeToString(sum[:])
}

// check login cookie is valid
func signedIn(config Config, r *http.Request) bool {
	cookie, err := r.Cookie(cookieName)
	if err != nil || config.Password == "" {
		return false
	}
	want := sessionValue(config)
	got := cookie.Value
	if len(got) != len(want) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(got), []byte(want)) == 1
}

// Add login cookie to response to marks future requests as signed in.
func setSession(w http.ResponseWriter, config Config) {
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    sessionValue(config),
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
}

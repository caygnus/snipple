package admin

import (
	"crypto/subtle"
	"net/http"
)

const (
	username = "admin"
	realm    = `Basic realm="snipple-admin"`
)

func BasicAuth(next http.Handler, password string) http.Handler {
	if password == "" {
		return http.NotFoundHandler()
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, _ := r.BasicAuth()
		userOK := subtle.ConstantTimeCompare([]byte(user), []byte(username))
		passOK := subtle.ConstantTimeCompare([]byte(pass), []byte(password))

		if userOK&passOK != 1 {
			w.Header().Set("WWW-Authenticate", realm)
			http.Error(w, "unauthorized", http.StatusUnauthorized)

			return
		}

		next.ServeHTTP(w, r)
	})
}

package routes

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"

	"github.com/suwahadi/seafarerscrew/backend/internal/middleware"
)

func TestStoredFilesNeedASignedInAdmin(t *testing.T) {
	r := chi.NewRouter()
	Admin(r, AdminDeps{Origin: "https://admin.example.com", Authenticator: rejectingAuth{}, Counter: &recordingCounter{}})
	const id = "6f1f4c0e-1111-7222-8333-944455556666"
	for _, path := range []string{"/files/" + id + "/content", "/files/" + id + "/url"} {
		for _, cookie := range []string{"", "stale"} {
			t.Run(path+" cookie="+cookie, func(t *testing.T) {
				req := httptest.NewRequest(http.MethodGet, AdminPrefix+path, nil)
				if cookie != "" {
					req.AddCookie(&http.Cookie{Name: middleware.SessionCookie, Value: cookie})
				}
				rec := httptest.NewRecorder()

				r.ServeHTTP(rec, req)

				assert.Equal(t, http.StatusUnauthorized, rec.Code)
				assert.NotContains(t, rec.Body.String(), "RIFF")
			})
		}
	}
}

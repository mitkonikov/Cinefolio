package httpapi

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestStaticDirectoryRedirect(t *testing.T) {
	root := t.TempDir()
	mux := http.NewServeMux()
	mux.Handle("/", static(root))

	for _, tc := range []struct {
		directory string
		request   string
		location  string
	}{
		{directory: "admin", request: "/admin", location: "/admin/"},
		{directory: "reports #1", request: "/reports%20%231", location: "/reports%20%231/"},
	} {
		t.Run(tc.directory, func(t *testing.T) {
			directory := filepath.Join(root, tc.directory)
			if err := os.Mkdir(directory, 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(directory, "index.html"), []byte("index"), 0600); err != nil {
				t.Fatal(err)
			}

			redirect := httptest.NewRecorder()
			mux.ServeHTTP(redirect, httptest.NewRequest(http.MethodGet, tc.request, nil))
			if got := redirect.Header().Get("Location"); redirect.Code != http.StatusPermanentRedirect || got != tc.location {
				t.Fatalf("got status %d and Location %q, want %d and %q", redirect.Code, got, http.StatusPermanentRedirect, tc.location)
			}

			page := httptest.NewRecorder()
			mux.ServeHTTP(page, httptest.NewRequest(http.MethodGet, tc.location, nil))
			if page.Code != http.StatusOK || page.Body.String() != "index" {
				t.Fatalf("got status %d and body %q, want %d and %q", page.Code, page.Body.String(), http.StatusOK, "index")
			}
		})
	}
}

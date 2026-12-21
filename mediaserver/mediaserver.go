package mediaserver

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"
)

const addr = "0.0.0.0:9006"

// Start serves the files in ./cache under /cache/ in the background.
func Start() *http.Server {
	srv := &http.Server{
		Addr:              addr,
		Handler:           handler("cache"),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			log.Printf("media server: %v", err)
		}
	}()

	return srv
}

// Stop lets in-flight requests finish, for up to 5 seconds.
func Stop(srv *http.Server) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("could not stop media server gracefully: %v", err)
	}
}

func handler(dir string) http.Handler {
	files := http.StripPrefix("/cache/", http.FileServer(http.Dir(dir)))

	mux := http.NewServeMux()
	mux.HandleFunc("GET /cache/", func(w http.ResponseWriter, r *http.Request) {
		// don't list directory contents
		if strings.HasSuffix(r.URL.Path, "/") {
			http.NotFound(w, r)
			return
		}
		// cached files are uploaded by users, so never let a browser run them as a page
		w.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		files.ServeHTTP(w, r)
	})
	return mux
}

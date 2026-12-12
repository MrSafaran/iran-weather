package main

import (
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	addr := flag.String("addr", envOr("ADDR", ":8080"), "server address")
	flag.Parse()

	server := &http.Server{
		Addr:              *addr,
		Handler:           newHandler(NewWeatherService()),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("Iran Weather running at %s", listenURL(*addr))
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

// newHandler wires the API routes around the weather service. It lives apart
// from main so the HTTP surface can be exercised with httptest.
func newHandler(weather *WeatherService) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /api/cities", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, cities)
	})
	mux.HandleFunc("GET /api/weather", func(w http.ResponseWriter, r *http.Request) {
		cityID := r.URL.Query().Get("city")
		if cityID == "" {
			cityID = "tehran"
		}
		city, ok := findCity(cityID)
		if !ok {
			writeError(w, http.StatusBadRequest, "Unknown city. Pick one from /api/cities.")
			return
		}

		result, err := weather.Get(r.Context(), city)
		if err != nil {
			log.Printf("weather for %s: %v", city.ID, err)
			writeError(w, http.StatusBadGateway, "Could not load weather data. Please try again.")
			return
		}
		writeJSON(w, http.StatusOK, result)
	})
	mux.Handle("/", frontendHandler("web/dist"))
	return withCORS(mux)
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func listenURL(addr string) string {
	if strings.HasPrefix(addr, ":") {
		return "http://localhost" + addr
	}
	return "http://" + addr
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if strings.HasPrefix(r.URL.Path, "/api") {
			w.Header().Set("Cache-Control", "no-store")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("write json: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// frontendHandler serves the built React app and falls back to index.html.
func frontendHandler(dist string) http.Handler {
	indexPath := filepath.Join(dist, "index.html")
	if _, err := os.Stat(indexPath); err != nil {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if strings.HasPrefix(r.URL.Path, "/api") {
				writeError(w, http.StatusNotFound, "Not found.")
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`<!doctype html>
<html><head><meta charset="utf-8"><title>Iran Weather API</title></head>
<body style="font-family:Segoe UI,sans-serif;background:#07111c;color:#eaf2fb;padding:48px;line-height:1.6">
<h1>Iran Weather API is running</h1>
<p>The React frontend has not been built yet.</p>
<p>Run <code>cd web &amp;&amp; npm install &amp;&amp; npm run build</code>, then restart the server.</p>
<p>For development run <code>npm run dev</code> inside <code>web</code> and open the Vite URL.</p>
<p>API: <a style="color:#f8c15b" href="/api/cities">/api/cities</a> · <a style="color:#f8c15b" href="/api/weather?city=tehran">/api/weather?city=tehran</a></p>
</body></html>`))
		})
	}

	files := http.FileServer(http.Dir(dist))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api") {
			writeError(w, http.StatusNotFound, "Not found.")
			return
		}

		rel := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if rel != "" {
			if info, err := os.Stat(filepath.Join(dist, filepath.FromSlash(rel))); err == nil && !info.IsDir() {
				files.ServeHTTP(w, r)
				return
			}
			// Missing asset files should be real 404s, not the SPA shell.
			if path.Ext(rel) != "" && path.Ext(rel) != ".html" {
				http.NotFound(w, r)
				return
			}
		}
		http.ServeFile(w, r, indexPath)
	})
}

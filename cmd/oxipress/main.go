// Command oxipress serves a WordPress database without PHP (Go edition).
package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/oxipress/oxipress-go/internal/rest"
	"github.com/oxipress/oxipress-go/internal/store"
)

func main() {
	dsn := flag.String("dsn", os.Getenv("OXIPRESS_DSN"), "MySQL/MariaDB DSN, e.g. user:pass@tcp(127.0.0.1:3306)/wordpress")
	prefix := flag.String("prefix", envOr("OXIPRESS_TABLE_PREFIX", "wp_"), "WordPress table prefix")
	listen := flag.String("listen", envOr("OXIPRESS_LISTEN", "127.0.0.1:8081"), "address to listen on")
	flag.Parse()
	if *dsn == "" {
		log.Fatal("oxipress: set --dsn or OXIPRESS_DSN")
	}
	st, err := store.Open(*dsn, *prefix)
	if err != nil {
		log.Fatalf("oxipress: database: %v", err)
	}
	defer st.Close()

	mux := http.NewServeMux()
	rest.Register(mux, st)
	srv := &http.Server{Addr: *listen, Handler: logRequests(mux), ReadHeaderTimeout: 10 * time.Second}
	log.Printf("oxipress-go listening on %s", *listen)
	log.Fatal(srv.ListenAndServe())
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func logRequests(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		h.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.RequestURI(), time.Since(start))
	})
}

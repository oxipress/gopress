// Package rest serves the WordPress REST API (wp-json) from the database.
package rest

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/oxipress/oxipress-go/internal/phpjson"
	"github.com/oxipress/oxipress-go/internal/store"
	"github.com/oxipress/oxipress-go/internal/wp"
)

// Register mounts the implemented routes. Everything else under /wp-json/
// answers 501 so a proxy can fall back to another backend.
func Register(mux *http.ServeMux, st *store.Store) {
	s := &server{st: st}
	mux.HandleFunc("GET /wp-json/wp/v2/categories", s.terms("category", "categories"))
	mux.HandleFunc("GET /wp-json/wp/v2/tags", s.terms("post_tag", "tags"))
	mux.HandleFunc("/wp-json/", notImplemented)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok\n")) })
}

type server struct{ st *store.Store }

// site holds the options a request needs.
type site struct {
	home    string
	rewrite wp.Rewrite
}

func (s *server) site() (site, error) {
	home, err := s.st.Option("home")
	if err != nil {
		return site{}, err
	}
	pl, err := s.st.Option("permalink_structure")
	if err != nil {
		return site{}, err
	}
	return site{home: home, rewrite: wp.NewRewrite(pl)}, nil
}

// restURL is rest_url( $path ).
func (st site) restURL(path string) string {
	path = strings.TrimLeft(path, "/")
	if st.rewrite.UsingPermalinks() {
		return wp.Trailingslashit(wp.HomeURL(st.home, "wp-json")) + path
	}
	return wp.HomeURL(st.home, "index.php") + "?rest_route=/" + path
}

// query keeps the raw query parameters in request order, like
// WP_REST_Request::get_query_params() does for add_query_arg().
type query []struct{ k, v string }

func parseQuery(raw string) query {
	var q query
	for _, part := range strings.Split(raw, "&") {
		if part == "" {
			continue
		}
		k, v, _ := strings.Cut(part, "=")
		k, _ = url.QueryUnescape(k)
		v, _ = url.QueryUnescape(v)
		q = append(q, struct{ k, v string }{k, v})
	}
	return q
}

func (q query) get(k string) (string, bool) {
	for _, kv := range q {
		if kv.k == k {
			return kv.v, true
		}
	}
	return "", false
}

// with is add_query_arg( $k, $v, ... ) on the parameter list: replaces in
// place or appends.
func (q query) with(k, v string) query {
	out := append(query{}, q...)
	for i := range out {
		if out[i].k == k {
			out[i].v = v
			return out
		}
	}
	return append(out, struct{ k, v string }{k, v})
}

// encode is urlencode_deep + build_query (spaces as "+", like urlencode()).
func (q query) encode() string {
	parts := make([]string, 0, len(q))
	for _, kv := range q {
		parts = append(parts, url.QueryEscape(kv.k)+"="+url.QueryEscape(kv.v))
	}
	return strings.Join(parts, "&")
}

func addQuery(base string, q query) string {
	if len(q) == 0 {
		return base
	}
	sep := "?"
	if strings.Contains(base, "?") {
		sep = "&"
	}
	return base + sep + q.encode()
}

func intParam(q query, k string, def int64) (int64, bool) {
	v, ok := q.get(k)
	if !ok || v == "" {
		return def, true
	}
	n, err := strconv.ParseInt(v, 10, 64)
	return n, err == nil
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	h := w.Header()
	h.Set("Content-Type", "application/json; charset=UTF-8")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Access-Control-Expose-Headers", "X-WP-Total, X-WP-TotalPages, Link")
	h.Set("Access-Control-Allow-Headers", "Authorization, X-WP-Nonce, Content-Disposition, Content-MD5, Content-Type")
	h.Set("Allow", "GET")
	w.WriteHeader(status)
	w.Write([]byte(phpjson.Encode(body)))
}

func restError(w http.ResponseWriter, status int, code, msg string, data phpjson.Object) {
	writeJSON(w, status, phpjson.Object{{"code", code}, {"message", msg}, {"data", append(phpjson.Object{{"status", status}}, data...)}})
}

func notImplemented(w http.ResponseWriter, r *http.Request) {
	restError(w, http.StatusNotImplemented, "oxipress_not_implemented",
		"This REST route is not implemented in Oxipress (Go) yet.", nil)
}

func serverError(w http.ResponseWriter, err error) {
	restError(w, http.StatusInternalServerError, "oxipress_db_error", err.Error(), nil)
}

// curies is the "curies" link WP_REST_Server adds to every response.
func curies() []phpjson.Object {
	return []phpjson.Object{{{"name", "wp"}, {"href", "https://api.w.org/{rel}"}, {"templated", true}}}
}

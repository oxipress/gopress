package rest

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/oxipress/oxipress-go/internal/phpjson"
)

type term struct {
	id, parent, count int64
	name, slug, desc  string
}

// supported query parameters of WP_REST_Terms_Controller::get_items(); any
// other known parameter answers 501 instead of a silently different result.
var termParams = map[string]bool{"page": true, "per_page": true, "order": true, "orderby": true,
	"hide_empty": true, "parent": true, "search": true, "slug": true, "include": true, "exclude": true}
var termParamsTodo = map[string]bool{"context": true, "_fields": true, "_embed": true, "post": true, "include_slugs": true, "_envelope": true, "_jsonp": true}

func (s *server) terms(taxonomy, restBase string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		q := parseQuery(r.URL.RawQuery)
		for _, kv := range q {
			if termParamsTodo[kv.k] && !(kv.k == "context" && kv.v == "view") {
				notImplemented(w, r)
				return
			}
			if kv.k == "parent" && taxonomy != "category" {
				// tags have no "parent" argument: WordPress ignores it
				continue
			}
		}
		st, err := s.site()
		if err != nil {
			serverError(w, err)
			return
		}
		page, ok1 := intParam(q, "page", 1)
		perPage, ok2 := intParam(q, "per_page", 10)
		if !ok1 || page < 1 {
			restError(w, 400, "rest_invalid_param", "Invalid parameter(s): page", phpjson.Object{{"params", phpjson.Object{{"page", "page must be greater than or equal to 1"}}}})
			return
		}
		if !ok2 || perPage < 1 || perPage > 100 {
			restError(w, 400, "rest_invalid_param", "Invalid parameter(s): per_page", phpjson.Object{{"params", phpjson.Object{{"per_page", "per_page must be between 1 (inclusive) and 100 (inclusive)"}}}})
			return
		}
		where := []string{"tt.taxonomy = ?"}
		args := []any{taxonomy}
		if v, ok := q.get("hide_empty"); ok && (v == "1" || v == "true") {
			where = append(where, "tt.count > 0")
		}
		if v, ok := q.get("parent"); ok && taxonomy == "category" && v != "" {
			n, err := strconv.ParseInt(v, 10, 64)
			if err != nil {
				notImplemented(w, r)
				return
			}
			where = append(where, "tt.parent = ?")
			args = append(args, n)
		}
		if v, ok := q.get("search"); ok && v != "" {
			like := "%" + likeEscape(v) + "%"
			where = append(where, "((t.name LIKE ?) OR (t.slug LIKE ?))")
			args = append(args, like, like)
		}
		if v, ok := q.get("slug"); ok && v != "" {
			slugs := strings.Split(v, ",")
			where = append(where, "t.slug IN ("+placeholders(len(slugs))+")")
			for _, sl := range slugs {
				args = append(args, strings.TrimSpace(sl))
			}
		}
		for _, p := range []struct{ k, op string }{{"include", "IN"}, {"exclude", "NOT IN"}} {
			if v, ok := q.get(p.k); ok && v != "" {
				ids, err := idList(v)
				if err != nil {
					notImplemented(w, r)
					return
				}
				where = append(where, "t.term_id "+p.op+" ("+placeholders(len(ids))+")")
				for _, id := range ids {
					args = append(args, id)
				}
			}
		}
		orderby := map[string]string{"": "t.name", "name": "t.name", "id": "t.term_id", "slug": "t.slug",
			"count": "tt.count", "description": "tt.description", "term_group": "t.term_group"}
		ob, _ := q.get("orderby")
		col, ok := orderby[ob]
		if !ok {
			notImplemented(w, r)
			return
		}
		dir := "ASC"
		if v, _ := q.get("order"); strings.EqualFold(v, "desc") {
			dir = "DESC"
		}
		from := fmt.Sprintf("FROM %s t INNER JOIN %s tt ON t.term_id = tt.term_id WHERE %s",
			s.st.T("terms"), s.st.T("term_taxonomy"), strings.Join(where, " AND "))
		var total int64
		if err := s.st.DB.QueryRow("SELECT COUNT(*) "+from, args...).Scan(&total); err != nil {
			serverError(w, err)
			return
		}
		maxPages := (total + perPage - 1) / perPage
		// Unlike the posts controller, the terms controller does not reject a
		// page past the end: it answers [] with 200.
		rows, err := s.st.DB.Query(fmt.Sprintf("SELECT t.term_id, t.name, t.slug, tt.description, tt.parent, tt.count %s ORDER BY %s %s LIMIT %d OFFSET %d",
			from, col, dir, perPage, (page-1)*perPage), args...)
		if err != nil {
			serverError(w, err)
			return
		}
		var list []term
		for rows.Next() {
			var t term
			if err := rows.Scan(&t.id, &t.name, &t.slug, &t.desc, &t.parent, &t.count); err != nil {
				rows.Close()
				serverError(w, err)
				return
			}
			list = append(list, t)
		}
		rows.Close()
		base, _ := s.st.Option(map[string]string{"category": "category_base", "post_tag": "tag_base"}[taxonomy])
		out := make([]any, 0, len(list))
		var tree map[int64]node
		if taxonomy == "category" && st.rewrite.UsingPermalinks() {
			if tree, err = s.termTree(taxonomy); err != nil {
				serverError(w, err)
				return
			}
		}
		for _, t := range list {
			anc := ancestors(tree, t.parent)
			links := phpjson.Object{
				{"self", []phpjson.Object{{{"href", st.restURL("wp/v2/" + restBase + "/" + strconv.FormatInt(t.id, 10))}, {"targetHints", phpjson.Object{{"allow", []string{"GET"}}}}}}},
				{"collection", []phpjson.Object{{{"href", st.restURL("wp/v2/" + restBase)}}}},
				{"about", []phpjson.Object{{{"href", st.restURL("wp/v2/taxonomies/" + taxonomy)}}}},
			}
			if t.parent != 0 {
				links = append(links, phpjson.KV{K: "up", V: []phpjson.Object{{{"embeddable", true}, {"href", st.restURL("wp/v2/" + restBase + "/" + strconv.FormatInt(t.parent, 10))}}}})
			}
			links = append(links,
				phpjson.KV{K: "wp:post_type", V: []phpjson.Object{{{"href", st.restURL("wp/v2/posts") + "?" + restBase + "=" + strconv.FormatInt(t.id, 10)}}}},
				phpjson.KV{K: "curies", V: curies()})
			item := phpjson.Object{{"id", t.id}, {"count", t.count}, {"description", t.desc},
				{"link", st.rewrite.TermLink(st.home, taxonomy, base, t.slug, t.id, anc)},
				{"name", t.name}, {"slug", t.slug}, {"taxonomy", taxonomy}}
			if taxonomy == "category" {
				item = append(item, phpjson.KV{K: "parent", V: t.parent})
			}
			item = append(item, phpjson.KV{K: "meta", V: phpjson.Object{}}, phpjson.KV{K: "_links", V: links})
			out = append(out, item)
		}
		h := w.Header()
		h.Set("X-WP-Total", strconv.FormatInt(total, 10))
		h.Set("X-WP-TotalPages", strconv.FormatInt(maxPages, 10))
		basePage := st.restURL("wp/v2/" + restBase)
		var link []string
		if page > 1 {
			prev := page - 1
			if prev > maxPages {
				prev = maxPages
			}
			link = append(link, "<"+addQuery(basePage, q.with("page", strconv.FormatInt(prev, 10)))+">; rel=\"prev\"")
		}
		if maxPages > page {
			link = append(link, "<"+addQuery(basePage, q.with("page", strconv.FormatInt(page+1, 10)))+">; rel=\"next\"")
		}
		if len(link) > 0 {
			h.Set("Link", strings.Join(link, ", "))
		}
		writeJSON(w, http.StatusOK, out)
	}
}

type node struct {
	slug   string
	parent int64
}

// termTree loads slug and parent of every term of the taxonomy in one query
// (get_ancestors() + get_term() per level would cost a query per level).
func (s *server) termTree(taxonomy string) (map[int64]node, error) {
	rows, err := s.st.DB.Query(fmt.Sprintf("SELECT t.term_id, t.slug, tt.parent FROM %s t INNER JOIN %s tt ON t.term_id = tt.term_id WHERE tt.taxonomy = ?",
		s.st.T("terms"), s.st.T("term_taxonomy")), taxonomy)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	tree := map[int64]node{}
	for rows.Next() {
		var id int64
		var n node
		if err := rows.Scan(&id, &n.slug, &n.parent); err != nil {
			return nil, err
		}
		tree[id] = n
	}
	return tree, rows.Err()
}

// ancestors returns the slugs from the root down to (and including) parent.
func ancestors(tree map[int64]node, parent int64) []string {
	var out []string
	seen := map[int64]bool{}
	for parent != 0 && !seen[parent] {
		n, ok := tree[parent]
		if !ok {
			break
		}
		seen[parent] = true
		out = append([]string{n.slug}, out...)
		parent = n.parent
	}
	return out
}

func placeholders(n int) string { return strings.TrimSuffix(strings.Repeat("?,", n), ",") }

func idList(v string) ([]int64, error) {
	var ids []int64
	for _, p := range strings.Split(v, ",") {
		n, err := strconv.ParseInt(strings.TrimSpace(p), 10, 64)
		if err != nil {
			return nil, err
		}
		ids = append(ids, n)
	}
	return ids, nil
}

// likeEscape is $wpdb->esc_like().
func likeEscape(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

// Package wp ports WordPress 7.1.5 behavior that does not need the database.
package wp

import "strings"

// Rewrite mirrors the parts of WP_Rewrite::init() used for links.
type Rewrite struct {
	PermalinkStructure string
	Front              string
	Root               string
	TrailingSlashes    bool
}

// NewRewrite is WP_Rewrite::init() for a permalink_structure option.
func NewRewrite(structure string) Rewrite {
	r := Rewrite{PermalinkStructure: structure}
	if i := strings.IndexByte(structure, '%'); i >= 0 {
		r.Front = structure[:i]
	} else {
		r.Front = structure
	}
	if strings.HasPrefix(structure, "/index.php") {
		r.Root = "index.php/"
	}
	r.TrailingSlashes = strings.HasSuffix(structure, "/")
	return r
}

// UsingPermalinks is WP_Rewrite::using_permalinks().
func (r Rewrite) UsingPermalinks() bool { return r.PermalinkStructure != "" }

// UsingIndexPermalinks is WP_Rewrite::using_index_permalinks().
func (r Rewrite) UsingIndexPermalinks() bool { return r.Root != "" }

// UserTrailingslashit is user_trailingslashit() without filters.
func (r Rewrite) UserTrailingslashit(url string) string {
	if r.TrailingSlashes {
		return Trailingslashit(url)
	}
	return Untrailingslashit(url)
}

// Trailingslashit is trailingslashit().
func Trailingslashit(s string) string { return Untrailingslashit(s) + "/" }

// Untrailingslashit is untrailingslashit().
func Untrailingslashit(s string) string { return strings.TrimRight(s, "/\\") }

// HomeURL is home_url( $path ) for a home option value.
func HomeURL(home, path string) string {
	if path == "" {
		return home
	}
	return strings.TrimRight(home, "/") + "/" + strings.TrimLeft(path, "/")
}

// TaxonomyPermastruct is the extra permastruct registered for category and
// post_tag (create_initial_taxonomies + WP_Rewrite::add_permastruct). It is
// empty without pretty permalinks.
func (r Rewrite) TaxonomyPermastruct(taxonomy, base string) string {
	if !r.UsingPermalinks() {
		return ""
	}
	slug, def := base, map[string]string{"category": "category", "post_tag": "tag"}[taxonomy]
	withFront := base == "" || r.UsingIndexPermalinks()
	if slug == "" {
		slug = def
	}
	name := taxonomy
	if withFront {
		return r.Front + slug + "/%" + name + "%"
	}
	return r.Root + slug + "/%" + name + "%"
}

// TermLink is get_term_link() for category and post_tag. ancestors are the
// slugs from the root down to the parent (hierarchical taxonomies only).
func (r Rewrite) TermLink(home, taxonomy, base, slug string, termID int64, ancestors []string) string {
	link := r.TaxonomyPermastruct(taxonomy, base)
	if link == "" {
		if taxonomy == "category" {
			return HomeURL(home, "?cat="+itoa(termID))
		}
		return HomeURL(home, "?tag="+slug)
	}
	path := slug
	if taxonomy == "category" && len(ancestors) > 0 {
		path = strings.Join(append(append([]string{}, ancestors...), slug), "/")
	}
	link = strings.ReplaceAll(link, "%"+taxonomy+"%", path)
	return HomeURL(home, r.UserTrailingslashit(link))
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

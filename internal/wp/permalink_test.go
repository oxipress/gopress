package wp

import "testing"

func TestTermLink(t *testing.T) {
	home := "https://example.com"
	cases := []struct {
		structure, tax, base, slug string
		anc                        []string
		want                       string
	}{
		{"/%postname%/", "category", "", "arte", nil, "https://example.com/category/arte/"},
		{"/%postname%/", "category", "/categorias", "arte", []string{"artigos"}, "https://example.com/categorias/artigos/arte/"},
		{"/blog/%postname%/", "category", "", "arte", nil, "https://example.com/blog/category/arte/"},
		{"/blog/%postname%", "post_tag", "", "luz", nil, "https://example.com/blog/tag/luz"},
		{"", "category", "", "arte", nil, "https://example.com/?cat=7"},
		{"", "post_tag", "", "luz", nil, "https://example.com/?tag=luz"},
		{"/index.php/%postname%/", "category", "temas", "arte", nil, "https://example.com/index.php/temas/arte/"},
	}
	for _, c := range cases {
		got := NewRewrite(c.structure).TermLink(home, c.tax, c.base, c.slug, 7, c.anc)
		if got != c.want {
			t.Errorf("%q %s %q: got %q want %q", c.structure, c.tax, c.base, got, c.want)
		}
	}
}

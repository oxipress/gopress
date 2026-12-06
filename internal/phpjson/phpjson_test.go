package phpjson

import (
	"strings"
	"testing"
)

// esc turns # into a backslash (keeps \u escapes out of the source).
func esc(s string) string { return strings.ReplaceAll(s, "#", "\\") }

func TestEncode(t *testing.T) {
	cases := []struct {
		v    any
		want string
	}{
		{"Religião / Fé", esc(`"Religi#u00e3o \/ F#u00e9"`)},
		{"\U0001F600", esc(`"#ud83d#ude00"`)},
		{"<a href=\"x\">&</a>", `"<a href=\"x\">&<\/a>"`},
		{Object{{"b", 1}, {"a", []any{true, nil}}}, `{"b":1,"a":[true,null]}`},
		{Object{}, `[]`},
		{EmptyObject{}, `{}`},
		{[]int64{3, 4}, `[3,4]`},
	}
	for _, c := range cases {
		if got := Encode(c.v); got != c.want {
			t.Errorf("Encode(%#v) = %s, want %s", c.v, got, c.want)
		}
	}
}

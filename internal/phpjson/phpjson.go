// Package phpjson encodes values exactly like PHP's json_encode() with the
// default flags WordPress uses for REST responses: "/" becomes "\/", every
// non-ASCII character becomes \uXXXX (UTF-16), and object keys keep their
// insertion order, as PHP arrays do.
package phpjson

import (
	"strconv"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// KV is one member of an ordered object.
type KV struct {
	K string
	V any
}

// Object is an ordered JSON object (a PHP associative array).
type Object []KV

// Encode returns the json_encode() text of v. Supported: nil, bool, int,
// int64, float64, string, []any, Object, []Object, []string, []int64.
func Encode(v any) string {
	var b strings.Builder
	enc(&b, v)
	return b.String()
}

func enc(b *strings.Builder, v any) {
	switch x := v.(type) {
	case nil:
		b.WriteString("null")
	case bool:
		if x {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
	case int:
		b.WriteString(strconv.Itoa(x))
	case int64:
		b.WriteString(strconv.FormatInt(x, 10))
	case float64:
		b.WriteString(strconv.FormatFloat(x, 'g', 17, 64))
	case string:
		str(b, x)
	case Object:
		if len(x) == 0 {
			// PHP encodes an empty array as [] (WordPress casts to object
			// where it wants {}; use EmptyObject for that).
			b.WriteString("[]")
			return
		}
		b.WriteByte('{')
		for i, kv := range x {
			if i > 0 {
				b.WriteByte(',')
			}
			str(b, kv.K)
			b.WriteByte(':')
			enc(b, kv.V)
		}
		b.WriteByte('}')
	case EmptyObject:
		b.WriteString("{}")
	case []Object:
		list(b, len(x), func(i int) any { return x[i] })
	case []any:
		list(b, len(x), func(i int) any { return x[i] })
	case []string:
		list(b, len(x), func(i int) any { return x[i] })
	case []int64:
		list(b, len(x), func(i int) any { return x[i] })
	default:
		panic("phpjson: unsupported type")
	}
}

// EmptyObject encodes as {} (a stdClass or (object) array()).
type EmptyObject struct{}

func list(b *strings.Builder, n int, at func(int) any) {
	b.WriteByte('[')
	for i := 0; i < n; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		enc(b, at(i))
	}
	b.WriteByte(']')
}

const hex = "0123456789abcdef"

func str(b *strings.Builder, s string) {
	b.WriteByte('"')
	for i := 0; i < len(s); {
		c := s[i]
		if c < utf8.RuneSelf {
			switch c {
			case '"':
				b.WriteString(`\"`)
			case '\\':
				b.WriteString(`\\`)
			case '/':
				b.WriteString(`\/`)
			case '\b':
				b.WriteString(`\b`)
			case '\f':
				b.WriteString(`\f`)
			case '\n':
				b.WriteString(`\n`)
			case '\r':
				b.WriteString(`\r`)
			case '\t':
				b.WriteString(`\t`)
			default:
				if c < 0x20 {
					b.WriteString(`\u00`)
					b.WriteByte(hex[c>>4])
					b.WriteByte(hex[c&0xf])
				} else {
					b.WriteByte(c)
				}
			}
			i++
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		i += size
		if r == utf8.RuneError && size == 1 {
			// PHP fails on invalid UTF-8; WordPress sanitizes first. Keep
			// the replacement character so the output stays valid.
			r = 0xfffd
		}
		if r >= 0x10000 {
			r1, r2 := utf16.EncodeRune(r)
			u(b, r1)
			u(b, r2)
		} else {
			u(b, r)
		}
	}
	b.WriteByte('"')
}

func u(b *strings.Builder, r rune) {
	b.WriteString(`\u`)
	b.WriteByte(hex[(r>>12)&0xf])
	b.WriteByte(hex[(r>>8)&0xf])
	b.WriteByte(hex[(r>>4)&0xf])
	b.WriteByte(hex[r&0xf])
}

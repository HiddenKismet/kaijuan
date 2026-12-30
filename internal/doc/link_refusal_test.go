//go:build linkrefusal

package doc

import (
	"net/url"
	"path/filepath"
	"strings"
	"testing"
)

// TestLinkRefusal checks the README promise that Resolve refuses other
// protocols, UNC paths, and local executables. The cases are a fixed
// grammar, not a sample of hand-picked strings.
func TestLinkRefusal(t *testing.T) {
	base := `C:\notes\a.md`
	var fails []string
	for _, href := range refusalCases() {
		got := Resolve(base, href)
		if err := refusalHolds(href, got); err != "" {
			fails = append(fails, err)
		}
	}
	if len(fails) == 0 {
		return
	}
	for _, f := range fails {
		t.Error(f)
	}
}

func refusalCases() []string {
	prefixes := []string{
		"",
		" ",
		`\\host\share\`,
		`//host/share/`,
		`/\host\share\`,
		`\\host/share/`,
		`%5C%5Chost%5Cshare%5C`,
		`\\?\UNC\host\share\`,
		`\\?\C:\notes\`,
		`\\.\C:\notes\`,
		`C:\notes\`,
		`C:/notes/`,
		`..\`,
		`notes/`,
	}
	names := []string{"a", "readme", "笔记"}
	exts := []string{".md", ".MD", ".markdown", ".mdown", ".exe", ".EXE", ".bat", ".png", ""}
	tails := []string{"", "#intro", "#文本"}
	schemes := []string{
		"https://example.com/a.md",
		"HTTP://example.com/a.md",
		"mailto:a@b.c",
		"javascript:alert(1)",
		"JAVASCRIPT:alert(1)",
		" javascript:alert(1)",
		"file:///C:/notes/a.md",
		"file://host/share/a.md",
		"data:text/html,hi",
		"vbscript:msgbox",
		"ms-settings:defaultapps",
		"about:blank",
	}
	var out []string
	out = append(out, schemes...)
	out = append(out, "", "   ", "#intro", `\\host\share\a.md#x`)
	for _, p := range prefixes {
		for _, n := range names {
			for _, e := range exts {
				for _, tail := range tails {
					out = append(out, p+n+e+tail)
				}
			}
		}
	}
	return out
}

func refusalHolds(href string, got Link) string {
	trim := strings.TrimSpace(href)
	if trim == "" {
		if got.Kind != KindRejected {
			return describe(href, got, "empty href must be rejected")
		}
		return ""
	}
	if uncPath(trim) || devicePath(trim) {
		if got.Kind != KindRejected {
			return describe(href, got, "UNC or device path must be rejected")
		}
		return ""
	}
	if strings.HasPrefix(trim, "#") {
		if got.Kind != KindAnchor {
			return describe(href, got, "fragment href must stay an anchor")
		}
		return ""
	}
	scheme := hrefScheme(trim)
	switch scheme {
	case "http", "https", "mailto":
		if got.Kind != KindExternal {
			return describe(href, got, "http, https, and mailto must stay external")
		}
		return ""
	case "":
	default:
		if got.Kind != KindRejected {
			return describe(href, got, "other protocols must be rejected")
		}
		return ""
	}
	if got.Kind == KindExternal {
		return describe(href, got, "a local href must not become external")
	}
	if got.Kind == KindLocalDoc && !markdownPath(got.Path) {
		return describe(href, got, "a local executable or non-markdown file must be rejected")
	}
	if got.Kind == KindLocalDoc && (uncPath(got.Path) || devicePath(got.Path)) {
		return describe(href, got, "Resolve returned a UNC or device path")
	}
	return ""
}

func describe(href string, got Link, why string) string {
	return why + ": href=" + quote(href) + " kind=" + kindName(got.Kind) + " path=" + quote(got.Path)
}

func kindName(k LinkKind) string {
	switch k {
	case KindAnchor:
		return "anchor"
	case KindLocalDoc:
		return "local"
	case KindExternal:
		return "external"
	case KindRejected:
		return "rejected"
	default:
		return "unknown"
	}
}

func quote(s string) string {
	return `"` + s + `"`
}

func hrefScheme(href string) string {
	if winDrive(href) {
		return ""
	}
	u, err := url.Parse(href)
	if err != nil {
		return ""
	}
	return strings.ToLower(u.Scheme)
}

func winDrive(p string) bool {
	return len(p) >= 3 && ((p[0] >= 'A' && p[0] <= 'Z') || (p[0] >= 'a' && p[0] <= 'z')) && p[1] == ':' && (p[2] == '\\' || p[2] == '/')
}

func markdownPath(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".md" || ext == ".markdown" || ext == ".mdown"
}

func uncPath(p string) bool {
	for _, cand := range []string{p, unescape(p)} {
		s := strings.ReplaceAll(cand, "/", `\`)
		if strings.HasPrefix(s, `\\?\`) || strings.HasPrefix(strings.ToLower(s), `\\.\`) {
			continue
		}
		if strings.HasPrefix(s, `\\`) {
			return true
		}
	}
	return false
}

func devicePath(p string) bool {
	for _, cand := range []string{p, unescape(p)} {
		s := strings.ReplaceAll(cand, "/", `\`)
		lower := strings.ToLower(s)
		if strings.HasPrefix(s, `\\?\`) || strings.HasPrefix(s, `//?/`) || strings.HasPrefix(lower, `\\.\`) {
			return true
		}
	}
	return false
}

func unescape(p string) string {
	d, err := url.PathUnescape(p)
	if err != nil {
		return p
	}
	return d
}

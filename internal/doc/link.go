package doc

import (
	"net/url"
	"path/filepath"
	"strings"
)

type LinkKind int

const (
	KindAnchor LinkKind = iota
	KindLocalDoc
	KindExternal
	KindRejected
)

type Link struct {
	Kind   LinkKind
	Dest   string
	Path   string
	Anchor string
}

func Resolve(basePath, href string) Link {
	href = strings.TrimSpace(href)
	if href == "" {
		return Link{Kind: KindRejected, Dest: href}
	}
	if networkPath(href) {
		return Link{Kind: KindRejected, Dest: href}
	}
	if strings.HasPrefix(href, "#") {
		return Link{Kind: KindAnchor, Dest: href, Anchor: decodeAnchor(strings.TrimPrefix(href, "#"))}
	}
	if winAbs(href) {
		return localDoc(href, fragmentOf(href), href)
	}
	u, err := url.Parse(href)
	if err != nil {
		return Link{Kind: KindRejected, Dest: href}
	}
	scheme := strings.ToLower(u.Scheme)
	switch scheme {
	case "http", "https", "mailto":
		return Link{Kind: KindExternal, Dest: href}
	case "file":
		return Link{Kind: KindRejected, Dest: href}
	case "":
	default:
		if winAbs(href) {
			return localDoc(href, "", href)
		}
		return Link{Kind: KindRejected, Dest: href}
	}
	pathPart := u.Path
	if pathPart == "" && u.Fragment != "" {
		return Link{Kind: KindAnchor, Dest: href, Anchor: decodeAnchor(u.Fragment)}
	}
	pathPart = filepath.FromSlash(pathPart)
	if filepath.IsAbs(pathPart) || winAbs(pathPart) {
		return localDoc(pathPart, decodeAnchor(u.Fragment), href)
	}
	if !isMarkdown(pathPart) {
		return Link{Kind: KindRejected, Dest: href}
	}
	dir := "."
	if basePath != "" {
		dir = filepath.Dir(basePath)
	}
	abs, err := filepath.Abs(filepath.Join(dir, pathPart))
	if err != nil {
		abs = filepath.Clean(filepath.Join(dir, pathPart))
	}
	return Link{
		Kind:   KindLocalDoc,
		Dest:   href,
		Path:   abs,
		Anchor: decodeAnchor(u.Fragment),
	}
}

func localDoc(path, anchor, href string) Link {
	path = filepath.Clean(path)
	if networkPath(path) || !isMarkdown(path) {
		return Link{Kind: KindRejected, Dest: href}
	}
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}
	return Link{Kind: KindLocalDoc, Dest: href, Path: path, Anchor: decodeAnchor(anchor)}
}

func decodeAnchor(s string) string {
	if s == "" {
		return ""
	}
	d, err := url.PathUnescape(s)
	if err != nil {
		return s
	}
	return d
}

func fragmentOf(href string) string {
	if i := strings.IndexByte(href, '#'); i >= 0 {
		return href[i+1:]
	}
	return ""
}

func networkPath(p string) bool {
	for _, cand := range []string{p, unescapeHref(p)} {
		s := strings.ReplaceAll(cand, "/", `\`)
		if strings.HasPrefix(s, `\\`) {
			return true
		}
	}
	return false
}

func unescapeHref(p string) string {
	d, err := url.PathUnescape(p)
	if err != nil {
		return p
	}
	return d
}

func winAbs(p string) bool {
	if len(p) >= 3 && ((p[0] >= 'A' && p[0] <= 'Z') || (p[0] >= 'a' && p[0] <= 'z')) && p[1] == ':' && (p[2] == '\\' || p[2] == '/') {
		return true
	}
	return false
}

func isMarkdown(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".md" || ext == ".markdown" || ext == ".mdown"
}

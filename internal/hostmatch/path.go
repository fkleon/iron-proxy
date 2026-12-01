package hostmatch

import (
	"path"
	"strings"
)

// MatchPath checks if reqPath matches a path pattern.
//
// A pattern containing a `**` segment is matched segment by segment: `**`
// matches zero or more whole path segments (it crosses `/`), while `*`
// matches a single segment and never crosses `/`. For example
// `/**/*.git*` matches `/.git`, `/repo.git` and `/a/b/.git`, and
// `/api/**/hooks` matches `/api/hooks` and `/api/team/hooks`.
//
// A pattern ending in `/*` (with no `**`) matches any path under that
// prefix (e.g. `/v1/*` matches `/v1/models` and `/v1`). All other patterns
// use path.Match glob semantics.
func MatchPath(pattern, reqPath string) bool {
	if strings.Contains(pattern, "**") {
		return matchDoubleStar(pattern, reqPath)
	}
	if strings.HasSuffix(pattern, "/*") {
		prefix := pattern[:len(pattern)-1] // "/v1/"
		base := pattern[:len(pattern)-2]   // "/v1"
		return strings.HasPrefix(reqPath, prefix) || reqPath == base
	}
	matched, _ := path.Match(pattern, reqPath)
	return matched
}

// matchDoubleStar matches the segments of pattern against the segments of
// reqPath. A `**` segment matches zero or more consecutive segments; every
// other segment must path.Match exactly one segment.
func matchDoubleStar(pattern, reqPath string) bool {
	pat := strings.Split(pattern, "/")
	req := strings.Split(reqPath, "/")

	// prev and cur hold dp rows: row[j] is whether the pattern prefix
	// matches the first j segments of reqPath.
	prev := make([]bool, len(req)+1)
	prev[0] = true
	for _, seg := range pat {
		cur := make([]bool, len(req)+1)
		if seg == "**" {
			// A `**` may match zero segments at the front.
			cur[0] = prev[0]
		}
		for j := 1; j <= len(req); j++ {
			switch {
			case seg == "**":
				// Zero segments (prev[j]) or one more segment (cur[j-1]).
				cur[j] = prev[j] || cur[j-1]
			case prev[j-1]:
				matched, _ := path.Match(seg, req[j-1])
				cur[j] = matched
			}
		}
		prev = cur
	}
	return prev[len(req)]
}

// MatchAnyPath returns true if reqPath matches any of the given patterns.
func MatchAnyPath(patterns []string, reqPath string) bool {
	for _, p := range patterns {
		if MatchPath(p, reqPath) {
			return true
		}
	}
	return false
}

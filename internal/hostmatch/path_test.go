package hostmatch

import "testing"

func TestMatchPath(t *testing.T) {
	tests := []struct {
		pattern string
		path    string
		want    bool
	}{
		// Exact matches.
		{"/v1/messages", "/v1/messages", true},
		{"/v1/messages", "/v1/complete", false},

		// Single-star glob: one segment, never crosses /.
		{"/v1/*", "/v1/models", true},
		{"/v1/*", "/v1", true},
		{"/v1/*", "/v1/models/embed", true}, // legacy prefix behavior
		{"/api/*/resource", "/api/org/resource", true},
		{"/api/*/resource", "/api/org/sub/resource", false},
		{"/api/*", "/api/v1/users", true},
		{"/api/*", "/api", true},
		{"/api/*", "/apiv1", false},
		{"/api/*", "/private", false},

		// `**` matches zero or more whole segments (crosses /).
		{"/**/.git", "/.git", true},
		{"/**/.git", "/repo/.git", true},
		{"/**/.git", "/a/b/.git", true},
		{"/**/.git", "/a/b/.git/config", false},
		{"/**/*.git*", "/.git", true},
		{"/**/*.git*", "/repo.git", true},
		{"/**/*.git*", "/a/b/.git", true},
		{"/**/*.git*", "/a/b/repo.git/info/refs", false},
		{"/**/*.git*", "/a/b/notgit", false},
		{"/api/**", "/api", true},
		{"/api/**", "/api/v1/users", true},
		{"/api/**", "/other", false},
		{"/**", "/", true},
		{"/**", "/anything/at/all", true},
		{"/api/**/hooks", "/api/hooks", true}, // ** matches zero segments
		{"/api/**/hooks", "/api/team/hooks", true},
		{"/api/**/hooks", "/api/a/b/hooks", true},
		{"/api/**/hooks", "/api/team/hook", false},
		{"/**/*.git", "/x.git", true},
		{"/**/*.git", "/a/b/x.git", true},
		{"/**/*.git", "/a/b/x.git/objects", false},
		{"/**/*.git/*", "/a/b/x.git/receive-pack", true},
		{"/**/*.git/*", "/a/b/x.git", false},
		{"/**/*.git/**", "/a/b/x.git/info/refs", true},
		{"/**/*.git/**", "/a/b/x.git", true},

		// Ordinary patterns keep path.Match semantics.
		{"/v1/me?sages", "/v1/messages", true},
		{"/v1/me?sages", "/v1/measages", true},
		{"/v1/me?sages", "/v1/messagese", false},

		// No trailing-slash surprises.
		{"/api/**", "/apiv1", false},
		{"/**/*.git*", "/a/empty", false},
	}

	for _, tt := range tests {
		if got := MatchPath(tt.pattern, tt.path); got != tt.want {
			t.Errorf("MatchPath(%q, %q) = %v, want %v", tt.pattern, tt.path, got, tt.want)
		}
	}
}

func TestMatchAnyPath(t *testing.T) {
	patterns := []string{"/api/*", "/**/.git"}

	cases := []struct {
		path string
		want bool
	}{
		{"/api/v1", true},
		{"/api/v1/users", true},
		{"/deep/nest/.git", true},
		{"/other", false},
	}
	for _, tt := range cases {
		if got := MatchAnyPath(patterns, tt.path); got != tt.want {
			t.Errorf("MatchAnyPath(%q, %q) = %v, want %v", patterns, tt.path, got, tt.want)
		}
	}

	if MatchAnyPath(nil, "/anything") {
		t.Error("MatchAnyPath with no patterns must not match")
	}
}

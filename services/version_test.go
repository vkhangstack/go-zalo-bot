package services

import (
	"os"
	"regexp"
	"strconv"
	"testing"
	"time"
)

// yamlValue returns the scalar stored under key in version.yml. The keys are
// unique in that file, so matching single lines is enough.
func yamlValue(t *testing.T, key string) string {
	t.Helper()
	data, err := os.ReadFile("../version.yml")
	if err != nil {
		t.Fatalf("failed to read version.yml: %v", err)
	}
	m := regexp.MustCompile(`(?m)^\s+` + key + `:\s*"?([^"#\s]*)`).FindSubmatch(data)
	if m == nil {
		t.Fatalf("key %q not found in version.yml", key)
	}
	return string(m[1])
}

// TestVersionMatchesYAML guards against version.go and version.yml drifting
// apart, without hard-coding a version that every release would break.
func TestVersionMatchesYAML(t *testing.T) {
	tests := []struct {
		key string
		got string
	}{
		{"major", strconv.Itoa(VersionMajor())},
		{"minor", strconv.Itoa(VersionMinor())},
		{"patch", strconv.Itoa(VersionPatch())},
		{"prerelease", VersionPreRelease()},
		{"name", SDKName()},
		{"full_version", Version()},
		{"user_agent", UserAgent()},
		{"date", ReleaseDate()},
		{"branch", ReleaseBranch()},
	}

	for _, tt := range tests {
		t.Run(tt.key, func(t *testing.T) {
			if want := yamlValue(t, tt.key); tt.got != want {
				t.Errorf("version.go has %q, version.yml has %q", tt.got, want)
			}
		})
	}
}

func TestReleaseDate(t *testing.T) {
	if _, err := time.Parse("2006-01-02", ReleaseDate()); err != nil {
		t.Errorf("ReleaseDate() = %q, want YYYY-MM-DD", ReleaseDate())
	}
}

func TestVersionDetails(t *testing.T) {
	want := map[string]interface{}{
		"version":        Version(),
		"major":          VersionMajor(),
		"minor":          VersionMinor(),
		"patch":          VersionPatch(),
		"prerelease":     VersionPreRelease(),
		"sdk_name":       SDKName(),
		"user_agent":     UserAgent(),
		"release_date":   ReleaseDate(),
		"release_branch": ReleaseBranch(),
	}

	details := VersionDetails()
	if len(details) != len(want) {
		t.Errorf("VersionDetails() has %d fields, want %d", len(details), len(want))
	}
	for field, value := range want {
		if details[field] != value {
			t.Errorf("VersionDetails()[%q] = %v, want %v", field, details[field], value)
		}
	}
}

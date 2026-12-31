package services

import "fmt"

// Version information, compiled into the binary. scripts/release.sh updates
// these values together with version.yml; do not edit them by hand.
const (
	sdkName           = "Go-Zalo-Bot-SDK"
	versionMajor      = 0
	versionMinor      = 0
	versionPatch      = 5
	versionPreRelease = ""
	releaseDate       = "2026-07-19"
	releaseBranch     = "master"
)

// Version returns the full semantic version string (e.g., "0.0.1" or "0.1.0-beta")
func Version() string {
	version := fmt.Sprintf("%d.%d.%d", versionMajor, versionMinor, versionPatch)
	if versionPreRelease != "" {
		version += "-" + versionPreRelease
	}
	return version
}

// UserAgent returns the User-Agent string used in HTTP requests
// Format: Go-Zalo-Bot-SDK/0.0.1
func UserAgent() string {
	return sdkName + "/" + Version()
}

// SDKName returns the SDK name
func SDKName() string {
	return sdkName
}

// VersionMajor returns the major version number
func VersionMajor() int {
	return versionMajor
}

// VersionMinor returns the minor version number
func VersionMinor() int {
	return versionMinor
}

// VersionPatch returns the patch version number
func VersionPatch() int {
	return versionPatch
}

// VersionPreRelease returns the pre-release identifier
func VersionPreRelease() string {
	return versionPreRelease
}

// ReleaseDate returns the release date
func ReleaseDate() string {
	return releaseDate
}

// ReleaseBranch returns the release branch
func ReleaseBranch() string {
	return releaseBranch
}

// VersionDetails returns detailed version information
func VersionDetails() map[string]interface{} {
	return map[string]interface{}{
		"version":        Version(),
		"major":          versionMajor,
		"minor":          versionMinor,
		"patch":          versionPatch,
		"prerelease":     versionPreRelease,
		"sdk_name":       sdkName,
		"user_agent":     UserAgent(),
		"release_date":   releaseDate,
		"release_branch": releaseBranch,
	}
}

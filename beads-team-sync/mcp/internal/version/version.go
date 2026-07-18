// Package version holds the build version, kept in lockstep with the
// plugin.json "version" field and the release tag.
package version

// Version is the semantic version (no leading "v"). Overridden at release
// build time via -ldflags "-X .../version.Version=<tag>".
var Version = "0.1.0"

package buildinfo

// These values are injected at build time via -ldflags -X.
var (
	Version = ""
	Commit  = ""
)

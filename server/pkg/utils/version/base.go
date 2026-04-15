package version

// Base version information.
var (
	gitCommit = "$Format:%H$" // sha1 from git, output of $(git rev-parse HEAD)

	gitBranch = "" // git branch name

	buildDate = "1970-01-01T00:00:00Z" // build date in ISO8601 format, output of $(date -u +'%Y-%m-%dT%H:%M:%SZ')

	binName = "" // binary name

	binVersion = "000000" // version
)

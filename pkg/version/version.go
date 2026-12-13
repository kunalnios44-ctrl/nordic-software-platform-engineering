package version

import "fmt"

var (
	Version   = "0.1.0"
	Commit    = "dev"
	BuildDate = "unknown"
)

func Info() string {
	return fmt.Sprintf("version=%s commit=%s build_date=%s", Version, Commit, BuildDate)
}

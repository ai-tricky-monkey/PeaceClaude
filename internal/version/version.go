package version

import "fmt"

var (
	Version = "0.4.1"
	Commit  = "dev"
)

func String() string {
	return fmt.Sprintf("peaceclaude %s (%s)", Version, Commit)
}

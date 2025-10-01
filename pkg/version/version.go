package version

import (
	_ "embed"
)

//go:embed version
var current string

func GetCurrent() string {
	return current
}

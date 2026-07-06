package platform

import (
	"os"
	"strings"
)

// IsTerminal reports whether the file is attached to a character device.
func IsTerminal(file *os.File) bool {
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func NoColor(flagValue bool) bool {
	if flagValue {
		return true
	}
	_, present := os.LookupEnv("NO_COLOR")
	return present
}

func CompactWorkingDir(path string, width int) string {
	if width < 60 || path == "" {
		return ""
	}
	home, err := os.UserHomeDir()
	if err == nil && home != "" && strings.HasPrefix(strings.ToLower(path), strings.ToLower(home)) {
		path = "~" + path[len(home):]
	}
	if width < 100 && len([]rune(path)) > 32 {
		runes := []rune(path)
		path = "..." + string(runes[len(runes)-29:])
	}
	return path
}

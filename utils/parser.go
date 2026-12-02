package utils

import (
	"os"
	"strings"
)

func Parse(path string) []string {
	f, err := os.ReadFile(path)

	if err != nil {
		panic(err)
	}

	return strings.Split(strings.TrimSpace(string(f)), "\n")
}

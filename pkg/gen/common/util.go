package common

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var nonAlphaNum = regexp.MustCompile(`[^a-zA-Z0-9]+`)

func ToCamel(s string) string {
	s = nonAlphaNum.ReplaceAllString(s, "_")
	parts := strings.Split(s, "_")
	var out strings.Builder
	for _, p := range parts {
		if p == "" {
			continue
		}
		out.WriteString(strings.ToUpper(p[:1]))
		if len(p) > 1 {
			out.WriteString(strings.ToLower(p[1:]))
		}
	}
	return out.String()
}

func ToLowerNoSep(s string) string {
	return strings.ToLower(nonAlphaNum.ReplaceAllString(s, ""))
}

// ReadModulePath reads module path from nearest go.mod upwards.
func ReadModulePath() (string, error) {
	dir, _ := os.Getwd()
	for {
		gomod := filepath.Join(dir, "go.mod")
		if fi, err := os.Stat(gomod); err == nil && !fi.IsDir() {
			f, err := os.Open(gomod)
			if err != nil {
				return "", err
			}
			defer f.Close()
			r := bufio.NewReader(f)
			line, _, err := r.ReadLine()
			if err != nil {
				return "", err
			}
			s := string(line)
			if strings.HasPrefix(s, "module ") {
				return strings.TrimSpace(strings.TrimPrefix(s, "module ")), nil
			}
			return "", nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", os.ErrNotExist
		}
		dir = parent
	}
}

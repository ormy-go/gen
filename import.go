package gen

import "strings"

var (
	importList = new(importPkgS).Add(
		"context",
		"database/sql",
		"strings",
		"",
		"github.com/ormy-go/ormy",
		"github.com/ormy-go/ormy/schema",
		"github.com/ormy-go/ormy/clause",
		"",
		"github.com/ormy-go/gen",
		"github.com/ormy-go/gen/field",
		"github.com/ormy-go/gen/helper",
		"",
		"github.com/ormy-go/dbresolver",
	)
	unitTestImportList = new(importPkgS).Add(
		"context",
		"fmt",
		"strconv",
		"testing",
		"",
		"github.com/ormy-go/sqlite",
		"github.com/ormy-go/ormy",
		// Listed so that goimports doesn't pick gorm's packages of the same name from the module cache.
		"github.com/ormy-go/ormy/clause",
		"github.com/ormy-go/gen",
		"github.com/ormy-go/gen/field",
	)
)

type importPkgS struct {
	paths []string
}

func (ip importPkgS) Add(paths ...string) *importPkgS {
	purePaths := make([]string, 0, len(paths)+1)
	for _, p := range paths {
		p = strings.TrimSpace(p)
		if p == "" {
			purePaths = append(purePaths, p)
			continue
		}

		if p[len(p)-1] != '"' {
			p = `"` + p + `"`
		}

		var exists bool
		for _, existsP := range ip.paths {
			if p == existsP {
				exists = true
				break
			}
		}
		if !exists {
			purePaths = append(purePaths, p)
		}
	}
	purePaths = append(purePaths, "")

	ip.paths = append(ip.paths, purePaths...)

	return &ip
}

func (ip importPkgS) Paths() []string { return ip.paths }

package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"sort"
	"strings"
)

// runUnregistered diffs constructors defined in internal/provider/*.go against
// constructors referenced from provider.go + integrations.go. Anything
// defined-but-unreferenced is unreachable from the live provider — customers
// can't use it and tfplugindocs won't render a doc page for it until someone
// hand-registers it.
//
// The root cause is that provider.go is in .genignore (preserves the custom
// Configure() auth chain plus the getIntegrationResources() append), so
// Speakeasy never updates its registration slices. See IGA-1741 for the
// redesign tracking issue.
func unregisteredConstructors(source fs.FS) (map[string][]string, error) {
	defined, err := collectConstructorsFrom(source)
	if err != nil {
		return nil, err
	}
	referenced, err := collectReferencesFrom(source)
	if err != nil {
		return nil, err
	}

	// Bucket missing constructors by kind so output groups stay stable.
	missing := map[string][]string{}
	for _, c := range defined {
		if !referenced[c.name] {
			missing[c.kind] = append(missing[c.kind], c.name)
		}
	}

	for _, names := range missing {
		sort.Strings(names)
	}
	return missing, nil
}

func runUnregistered() (int, error) {
	missing, err := unregisteredConstructors(os.DirFS("."))
	if err != nil {
		return 0, err
	}
	total := 0
	for _, names := range missing {
		total += len(names)
	}

	if total == 0 {
		return 0, nil
	}

	w := os.Stderr
	pln(w)
	pf(w, "WARNING [unregistered]: %d Speakeasy-generated constructor(s) are defined but unregistered.\n", total)
	pln(w, "         provider.go is in .genignore, so Speakeasy can't update its slices.")
	pln(w, "         Hand-add new entries to provider.go's registration methods")
	pln(w, "         (or integrations.go's getIntegrationResources() for integration_*).")
	pln(w, "         See IGA-1741 for the redesign tracking issue.")
	for _, kind := range allKinds() {
		names, ok := missing[kind]
		if !ok {
			continue
		}
		pf(w, "\n  %s (%d):\n", kindDisplay(kind), len(names))
		for _, n := range names {
			pf(w, "    %s\n", n)
		}
	}
	pln(w)
	return total, nil
}

func newUnregisteredNames(base, current fs.FS) ([]string, error) {
	before, err := unregisteredConstructors(base)
	if err != nil {
		return nil, err
	}
	after, err := unregisteredConstructors(current)
	if err != nil {
		return nil, err
	}
	existing := map[string]bool{}
	for _, names := range before {
		for _, name := range names {
			existing[name] = true
		}
	}
	var newNames []string
	for _, names := range after {
		for _, name := range names {
			if !existing[name] {
				newNames = append(newNames, name)
			}
		}
	}
	sort.Strings(newNames)
	return newNames, nil
}

func reportNewUnregistered(base string) (int, error) {
	revision, err := exec.Command("git", "merge-base", "HEAD", base).Output()
	if err != nil {
		return 0, fmt.Errorf("resolve registration audit base: %w", err)
	}
	data, err := exec.Command("git", "archive", "--format=zip", strings.TrimSpace(string(revision)), "--", "internal/provider").Output()
	if err != nil {
		return 0, fmt.Errorf("read registration audit base: %w", err)
	}
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return 0, err
	}
	names, err := newUnregisteredNames(archive, os.DirFS("."))
	if err != nil {
		return 0, err
	}
	if len(names) == 0 {
		pln(os.Stdout, "No newly unregistered provider constructors.")
		return 0, nil
	}
	pln(os.Stdout, "### Review new unregistered constructors")
	pln(os.Stdout)
	pln(os.Stdout, "Register the resources and data sources intended for this release in `internal/provider/provider.go`.")
	pln(os.Stdout, "For integrations, use `getIntegrationResources()` in `internal/provider/integrations.go`.")
	pln(os.Stdout, "Run `make generate-docs` after registration and commit the updated docs.")
	pln(os.Stdout)
	for _, name := range names {
		pf(os.Stdout, "- `%s`\n", name)
	}
	return len(names), nil
}

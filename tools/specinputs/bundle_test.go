package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAdoptPinsCompanionChangesWithIdenticalSpec(t *testing.T) {
	root := t.TempDir()
	spec := []byte("openapi: 3.1.0\n")
	initial := lock{Version: 1, OpenAPISHA256: checksum(spec), Overlays: []overlayFile{}}
	data, err := json.Marshal(initial)
	if err != nil {
		t.Fatal(err)
	}
	if err := writeFile(filepath.Join(root, specPath), spec); err != nil {
		t.Fatal(err)
	}
	if err := writeFile(filepath.Join(root, lockPath), data); err != nil {
		t.Fatal(err)
	}

	source := checksum([]byte("embedded spec"))
	deployed := deployedSpec{revision: strings.Repeat("a", 40), source: source, body: spec}
	file := "c1/api/example/v1/example.pb.example.terraform_overlay.yaml"
	first := "overlay: 1.1.0\n"
	bundle := overlayBundle{
		Version: 1, C1Revision: deployed.revision, APIGWVersion: "v0.7.0", SourceSHA256: source,
		Overlays: []bundleOverlay{{overlayFile: overlayFile{Path: file, SHA256: checksum([]byte(first))}, Content: first}},
	}
	if changed, err := adopt(root, initial, deployed, bundle); err != nil || !changed {
		t.Fatalf("first adoption: changed=%v, error=%v", changed, err)
	}
	current, err := readLock(root)
	if err != nil {
		t.Fatal(err)
	}
	next := "overlay: 1.1.0\ninfo: {title: new}\n"
	deployed.revision = strings.Repeat("b", 40)
	bundle.C1Revision = deployed.revision
	bundle.Overlays[0].Content = next
	bundle.Overlays[0].SHA256 = checksum([]byte(next))
	if changed, err := adopt(root, current, deployed, bundle); err != nil || !changed {
		t.Fatalf("overlay-only adoption: changed=%v, error=%v", changed, err)
	}
	current, err = readLock(root)
	if err != nil {
		t.Fatal(err)
	}
	if current.C1Revision != deployed.revision || current.OpenAPISHA256 != initial.OpenAPISHA256 {
		t.Fatalf("unexpected source lock: %+v", current)
	}
	if changed, err := adopt(root, current, deployed, bundle); err != nil || changed {
		t.Fatalf("identical refresh: changed=%v, error=%v", changed, err)
	}
	bundle.Overlays = nil
	if changed, err := adopt(root, current, deployed, bundle); err != nil || !changed {
		t.Fatalf("remove companion: changed=%v, error=%v", changed, err)
	}
	if _, err := os.Stat(filepath.Join(root, overlayDir, file)); !os.IsNotExist(err) {
		t.Fatalf("stale companion overlay: %v", err)
	}
}

func TestAdoptRejectsUnmatchedAndCorruptBundles(t *testing.T) {
	source := checksum([]byte("embedded spec"))
	deployed := deployedSpec{revision: strings.Repeat("a", 40), source: source}
	for _, tc := range []struct {
		name, revision, source, path, digest, want string
	}{
		{"other revision", strings.Repeat("b", 40), source, "", "", "does not match"},
		{"other source", deployed.revision, checksum(nil), "", "", "does not match"},
		{"unsafe path", deployed.revision, source, "c1/api/../outside.terraform_overlay.yaml", checksum(nil), "invalid companion overlay entry"},
		{"corrupt overlay", deployed.revision, source, "c1/api/example.terraform_overlay.yaml", checksum(nil), "checksum mismatch"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			bundle := overlayBundle{
				Version: 1, C1Revision: tc.revision, SourceSHA256: tc.source, APIGWVersion: "v0.7.0",
				Overlays: []bundleOverlay{{overlayFile: overlayFile{Path: tc.path, SHA256: tc.digest}, Content: "wrong"}},
			}
			if changed, err := adopt(root, lock{}, deployed, bundle); changed || err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("changed=%v, error=%v", changed, err)
			}
			entries, err := os.ReadDir(root)
			if err != nil || len(entries) != 0 {
				t.Fatalf("rejected bundle wrote files: %v, %v", entries, err)
			}
		})
	}
}

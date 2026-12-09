package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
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
	file := "c1/api/example/v1/example.pb.example.terraform_overlay.yaml"
	first := "overlay: 1.1.0\n"
	bundle := overlayBundle{
		Version: 1, C1Revision: strings.Repeat("a", 40), APIGWVersion: "v0.7.0", SourceSHA256: source,
		OpenAPI: string(spec), OpenAPISHA256: checksum(spec),
		Overlays: []bundleOverlay{{overlayFile: overlayFile{Path: file, SHA256: checksum([]byte(first))}, Content: first}},
	}
	if changed, err := adopt(root, initial, bundle); err != nil || !changed {
		t.Fatalf("first adoption: changed=%v, error=%v", changed, err)
	}
	current, err := readLock(root)
	if err != nil {
		t.Fatal(err)
	}
	next := "overlay: 1.1.0\ninfo: {title: new}\n"
	bundle.C1Revision = strings.Repeat("b", 40)
	bundle.Overlays[0].Content = next
	bundle.Overlays[0].SHA256 = checksum([]byte(next))
	if changed, err := adopt(root, current, bundle); err != nil || !changed {
		t.Fatalf("overlay-only adoption: changed=%v, error=%v", changed, err)
	}
	current, err = readLock(root)
	if err != nil {
		t.Fatal(err)
	}
	if current.C1Revision != bundle.C1Revision || current.OpenAPISHA256 != initial.OpenAPISHA256 {
		t.Fatalf("unexpected source lock: %+v", current)
	}
	if changed, err := adopt(root, current, bundle); err != nil || changed {
		t.Fatalf("identical refresh: changed=%v, error=%v", changed, err)
	}
	bundle.Overlays = []bundleOverlay{}
	if changed, err := adopt(root, current, bundle); err != nil || !changed {
		t.Fatalf("remove companion: changed=%v, error=%v", changed, err)
	}
	if _, err := os.Stat(filepath.Join(root, overlayDir, file)); !os.IsNotExist(err) {
		t.Fatalf("stale companion overlay: %v", err)
	}
}

func TestAdoptRejectsInvalidAndCorruptBundles(t *testing.T) {
	source := checksum([]byte("embedded spec"))
	const spec = "openapi: 3.1.0\n"
	revision := strings.Repeat("a", 40)
	digest := checksum([]byte(spec))
	for _, tc := range []struct {
		name, revision, source, specDigest, path, overlayDigest, want string
	}{
		{"invalid revision", "short", source, digest, "", "", "invalid Insulator bundle metadata"},
		{"invalid source digest", revision, "invalid", digest, "", "", "invalid Insulator bundle metadata"},
		{"corrupt spec", revision, source, checksum(nil), "", "", "OpenAPI checksum mismatch"},
		{"unsafe path", revision, source, digest, "c1/api/../outside.terraform_overlay.yaml", checksum(nil), "invalid companion overlay entry"},
		{"corrupt overlay", revision, source, digest, "c1/api/example.terraform_overlay.yaml", checksum(nil), "bundle checksum mismatch"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			bundle := overlayBundle{
				Version: 1, C1Revision: tc.revision, SourceSHA256: tc.source, APIGWVersion: "v0.7.0",
				OpenAPI: spec, OpenAPISHA256: tc.specDigest,
				Overlays: []bundleOverlay{{overlayFile: overlayFile{Path: tc.path, SHA256: tc.overlayDigest}, Content: "wrong"}},
			}
			if changed, err := adopt(root, lock{}, bundle); changed || err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("changed=%v, error=%v", changed, err)
			}
			entries, err := os.ReadDir(root)
			if err != nil || len(entries) != 0 {
				t.Fatalf("rejected bundle wrote files: %v, %v", entries, err)
			}
		})
	}
}

func TestFetchBundleUsesOneUnauthenticatedResponse(t *testing.T) {
	const spec = "openapi: 3.1.0\n"
	bundle := overlayBundle{
		Version: 1, C1Revision: strings.Repeat("a", 40), APIGWVersion: "v0.7.0", SourceSHA256: checksum(nil),
		OpenAPI: spec, OpenAPISHA256: checksum([]byte(spec)), Overlays: []bundleOverlay{},
	}
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/openapi-terraform.json" || r.Header.Get("Authorization") != "" {
			t.Errorf("unexpected bundle request: %s %s", r.Method, r.URL.Path)
		}
		if err := json.NewEncoder(w).Encode(bundle); err != nil {
			t.Error(err)
		}
	}))
	defer server.Close()

	deployed, err := fetchBundle(server.URL + "/api/v1/openapi-terraform.json")
	if err != nil {
		t.Fatal(err)
	}
	pin, err := deployed.pin()
	if err != nil || requests.Load() != 1 || pin.C1Revision != bundle.C1Revision || pin.OpenAPISHA256 != bundle.OpenAPISHA256 {
		t.Fatalf("requests=%d pin=%+v error=%v", requests.Load(), pin, err)
	}
}

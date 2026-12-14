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

	"gopkg.in/yaml.v3"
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
		Overlays: []bundleOverlay{{
			overlayFile: overlayFile{Path: file, SHA256: checksum([]byte(first))},
			Content:     map[string]any{"overlay": "1.1.0"},
		}},
	}
	if changed, err := adopt(root, initial, spec, bundle); err != nil || !changed {
		t.Fatalf("first adoption: changed=%v, error=%v", changed, err)
	}
	current, err := readLock(root)
	if err != nil {
		t.Fatal(err)
	}
	next := "info:\n    title: new\noverlay: 1.1.0\n"
	bundle.C1Revision = strings.Repeat("b", 40)
	bundle.Overlays[0].Content["info"] = map[string]any{"title": "new"}
	bundle.Overlays[0].SHA256 = checksum([]byte(next))
	if changed, err := adopt(root, current, spec, bundle); err != nil || !changed {
		t.Fatalf("overlay-only adoption: changed=%v, error=%v", changed, err)
	}
	current, err = readLock(root)
	if err != nil {
		t.Fatal(err)
	}
	if current.C1Revision != bundle.C1Revision || current.OpenAPISHA256 != initial.OpenAPISHA256 {
		t.Fatalf("unexpected source lock: %+v", current)
	}
	if changed, err := adopt(root, current, spec, bundle); err != nil || changed {
		t.Fatalf("identical refresh: changed=%v, error=%v", changed, err)
	}
	bundle.Overlays = []bundleOverlay{}
	if changed, err := adopt(root, current, spec, bundle); err != nil || !changed {
		t.Fatalf("remove companion: changed=%v, error=%v", changed, err)
	}
	if _, err := os.Stat(filepath.Join(root, overlayDir, file)); !os.IsNotExist(err) {
		t.Fatalf("stale companion overlay: %v", err)
	}
}

func TestBundleWireFormatsPinSameYAML(t *testing.T) {
	const file = "c1/api/example.terraform_overlay.yaml"
	const canonical = "actions:\n    - target: $.z\n    - target: $.a\noverlay: 1.1.0\n"
	bundle := overlayBundle{
		Version: 1, C1Revision: strings.Repeat("a", 40), APIGWVersion: "v0.7.0", SourceSHA256: checksum(nil),
		Overlays: []bundleOverlay{{
			overlayFile: overlayFile{Path: file, SHA256: checksum([]byte(canonical))},
			Content: map[string]any{
				"overlay": "1.1.0",
				"actions": []map[string]any{{"target": "$.z"}, {"target": "$.a"}},
			},
		}},
	}
	for name, encode := range map[string]func(any) ([]byte, error){"json": json.Marshal, "yaml": yaml.Marshal} {
		t.Run(name, func(t *testing.T) {
			encoded, err := encode(bundle)
			if err != nil {
				t.Fatal(err)
			}
			var decoded overlayBundle
			if err := yaml.Unmarshal(encoded, &decoded); err != nil {
				t.Fatal(err)
			}
			lock, contents, err := decoded.pin([]byte("openapi: 3.1.0\n"))
			if err != nil {
				t.Fatal(err)
			}
			if len(lock.Overlays) != 1 || string(contents[file]) != canonical {
				t.Fatalf("unexpected pinned YAML: %q", contents[file])
			}
		})
	}
}

func TestAdoptRejectsInvalidAndCorruptBundles(t *testing.T) {
	source := checksum([]byte("embedded spec"))
	const spec = "openapi: 3.1.0\n"
	revision := strings.Repeat("a", 40)
	for _, tc := range []struct {
		name, revision, source, spec, path, overlayDigest, want string
	}{
		{"invalid revision", "short", source, spec, "", "", "invalid Insulator bundle metadata"},
		{"invalid source digest", revision, "invalid", spec, "", "", "invalid Insulator bundle metadata"},
		{"empty spec", revision, source, "", "", "", "invalid Insulator bundle metadata"},
		{"unsafe path", revision, source, spec, "c1/api/../outside.terraform_overlay.yaml", checksum(nil), "invalid companion overlay entry"},
		{"corrupt overlay", revision, source, spec, "c1/api/example.terraform_overlay.yaml", checksum(nil), "bundle checksum mismatch"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			bundle := overlayBundle{
				Version: 1, C1Revision: tc.revision, SourceSHA256: tc.source, APIGWVersion: "v0.7.0",
				Overlays: []bundleOverlay{{
					overlayFile: overlayFile{Path: tc.path, SHA256: tc.overlayDigest},
					Content:     map[string]any{"overlay": "wrong"},
				}},
			}
			if changed, err := adopt(root, lock{}, []byte(tc.spec), bundle); changed || err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("changed=%v, error=%v", changed, err)
			}
			entries, err := os.ReadDir(root)
			if err != nil || len(entries) != 0 {
				t.Fatalf("rejected bundle wrote files: %v, %v", entries, err)
			}
		})
	}
}

func TestFetchInputsPairsMatchingDeployments(t *testing.T) {
	const spec = "openapi: 3.1.0\n"
	const yamlPath = "/api/v1/openapi.yaml"
	const bundlePath = "/api/v1/openapi-terraform.yaml"
	bundle := overlayBundle{
		Version: 1, C1Revision: strings.Repeat("a", 40), APIGWVersion: "v0.7.0", SourceSHA256: checksum(nil),
		Overlays: []bundleOverlay{},
	}
	for _, tc := range []struct {
		name, firstRevision, firstSource string
		mismatches, wantRequests         int32
	}{
		{"same deployment", bundle.C1Revision, bundle.SourceSHA256, 0, 1},
		{"overlay-only deployment skew", strings.Repeat("b", 40), bundle.SourceSHA256, 1, 2},
		{"source digest skew", bundle.C1Revision, checksum([]byte("older source")), maxPairAttempts, maxPairAttempts},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var yamlRequests, bundleRequests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.Header.Get("Authorization") != "" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
				switch r.URL.Path {
				case yamlPath:
					revision, source := bundle.C1Revision, bundle.SourceSHA256
					if yamlRequests.Add(1) <= tc.mismatches {
						revision, source = tc.firstRevision, tc.firstSource
					}
					w.Header().Set(revisionHeader, revision)
					w.Header().Set(sourceChecksumHeader, source)
					if _, err := w.Write([]byte(spec)); err != nil {
						t.Error(err)
					}
				case bundlePath:
					bundleRequests.Add(1)
					if err := yaml.NewEncoder(w).Encode(bundle); err != nil {
						t.Error(err)
					}
				default:
					http.NotFound(w, r)
				}
			}))
			defer server.Close()

			gotSpec, deployed, err := fetchInputs(server.URL+yamlPath, server.URL+bundlePath)
			if yamlRequests.Load() != tc.wantRequests || bundleRequests.Load() != tc.wantRequests {
				t.Fatalf("requests: YAML=%d overlays=%d, want %d each", yamlRequests.Load(), bundleRequests.Load(), tc.wantRequests)
			}
			if tc.mismatches == maxPairAttempts {
				if err == nil || !strings.Contains(err.Error(), "metadata from Insulator differ") {
					t.Fatalf("persistent mismatch: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			pin, _, err := deployed.pin(gotSpec)
			if err != nil || pin.C1Revision != bundle.C1Revision || pin.OpenAPISHA256 != checksum([]byte(spec)) {
				t.Fatalf("pin=%+v error=%v", pin, err)
			}
		})
	}
}

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"time"

	"gopkg.in/yaml.v3"
)

const insulatorHost = "insulator.conductor.one"
const insulatorSpec = "https://" + insulatorHost + "/api/v1/openapi.yaml"
const insulatorBundle = "https://" + insulatorHost + "/api/v1/openapi-terraform.yaml"
const maxDownload = 16 * 1024 * 1024
const maxPairAttempts = 3
const revisionHeader = "X-ConductorOne-Revision"
const sourceChecksumHeader = "X-ConductorOne-OpenAPI-Source-SHA256"

var revisionPattern = regexp.MustCompile(`^[a-f0-9]{40}$`)
var checksumPattern = regexp.MustCompile(`^[a-f0-9]{64}$`)
var overlayPattern = regexp.MustCompile(`^c1/(api|webhooks)/([a-zA-Z0-9_-]+/)*[a-zA-Z0-9_.-]+\.terraform(_entity)?_overlay\.yaml$`)

type overlayFile struct {
	Path   string `json:"path" yaml:"path"`
	SHA256 string `json:"sha256" yaml:"sha256"`
}

type lock struct {
	Version       int           `json:"version"`
	C1Revision    string        `json:"c1_revision,omitempty"`
	APIGWVersion  string        `json:"apigw_version,omitempty"`
	SourceSHA256  string        `json:"source_sha256,omitempty"`
	OpenAPISHA256 string        `json:"openapi_sha256"`
	Overlays      []overlayFile `json:"overlays"`
}

type bundleOverlay struct {
	overlayFile `yaml:",inline"`
	Content     map[string]any `json:"content" yaml:"content"`
}

type overlayBundle struct {
	Version      int             `json:"version" yaml:"version"`
	C1Revision   string          `json:"c1_revision" yaml:"c1_revision"`
	APIGWVersion string          `json:"apigw_version" yaml:"apigw_version"`
	SourceSHA256 string          `json:"source_sha256" yaml:"source_sha256"`
	Overlays     []bundleOverlay `json:"overlays" yaml:"overlays"`
}

func checksum(data []byte) string {
	digest := sha256.Sum256(data)
	return hex.EncodeToString(digest[:])
}

var httpClient = &http.Client{
	Timeout: 45 * time.Second,
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != "https" || len(via) > 10 {
			return fmt.Errorf("invalid download redirect")
		}
		if via[0].URL.Host == insulatorHost && req.URL.Host != insulatorHost {
			return fmt.Errorf("invalid Insulator bundle redirect")
		}
		return nil
	},
}

type downloadStatusError struct {
	host string
	code int
}

func (err *downloadStatusError) Error() string {
	return fmt.Sprintf("%s returned HTTP %d", err.host, err.code)
}

func download(address string, limit int64) ([]byte, http.Header, error) {
	req, err := http.NewRequest(http.MethodGet, address, nil)
	if err != nil {
		return nil, nil, err
	}
	response, err := httpClient.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, nil, &downloadStatusError{host: req.URL.Host, code: response.StatusCode}
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil {
		return nil, nil, err
	}
	if int64(len(data)) > limit {
		return nil, nil, fmt.Errorf("download from %s exceeds the size limit", req.URL.Host)
	}
	return data, response.Header, nil
}

func fetchInputs(specAddress, overlayAddress string) ([]byte, overlayBundle, error) {
	for attempt := 1; attempt <= maxPairAttempts; attempt++ {
		spec, headers, err := download(specAddress, maxDownload)
		if err != nil {
			return nil, overlayBundle{}, err
		}
		data, _, err := download(overlayAddress, maxDownload)
		if err != nil {
			return nil, overlayBundle{}, err
		}
		var bundle overlayBundle
		if err := yaml.Unmarshal(data, &bundle); err != nil {
			return nil, overlayBundle{}, err
		}
		if headers.Get(revisionHeader) == bundle.C1Revision && headers.Get(sourceChecksumHeader) == bundle.SourceSHA256 {
			return spec, bundle, nil
		}
		if attempt < maxPairAttempts {
			time.Sleep(250 * time.Millisecond)
		}
	}
	return nil, overlayBundle{}, fmt.Errorf("spec and overlay metadata from Insulator differ after %d attempts", maxPairAttempts)
}

func addOverlay(overlays map[string]string, item overlayFile) error {
	if !overlayPattern.MatchString(item.Path) || !checksumPattern.MatchString(item.SHA256) {
		return fmt.Errorf("invalid companion overlay entry %q", item.Path)
	}
	if _, duplicate := overlays[item.Path]; duplicate {
		return fmt.Errorf("duplicate companion overlay %q", item.Path)
	}
	overlays[item.Path] = item.SHA256
	return nil
}

func readLock(root string) (lock, error) {
	var current lock
	if err := readJSON(filepath.Join(root, lockPath), &current); err != nil {
		return lock{}, err
	}
	spec, err := os.ReadFile(filepath.Join(root, specPath))
	if err != nil {
		return lock{}, err
	}
	if current.Version != 1 || checksum(spec) != current.OpenAPISHA256 {
		return lock{}, fmt.Errorf("%s does not match %s", specPath, lockPath)
	}
	if current.C1Revision == "" {
		if current.SourceSHA256 != "" || current.APIGWVersion != "" || len(current.Overlays) != 0 {
			return lock{}, fmt.Errorf("a historical snapshot cannot carry C1 overlays or source metadata")
		}
	} else if !revisionPattern.MatchString(current.C1Revision) || !checksumPattern.MatchString(current.SourceSHA256) || current.APIGWVersion == "" {
		return lock{}, fmt.Errorf("invalid C1 source metadata")
	}
	expected := make(map[string]string, len(current.Overlays))
	for _, item := range current.Overlays {
		if err := addOverlay(expected, item); err != nil {
			return lock{}, err
		}
	}
	actual := make(map[string]string, len(expected))
	overlayRoot := filepath.Join(root, overlayDir)
	err = filepath.WalkDir(overlayRoot, func(path string, entry fs.DirEntry, err error) error {
		if os.IsNotExist(err) && path == overlayRoot {
			return nil
		}
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("companion overlay is not a regular file: %s", path)
		}
		relative, err := filepath.Rel(overlayRoot, path)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		actual[filepath.ToSlash(relative)] = checksum(data)
		return nil
	})
	if err != nil {
		return lock{}, err
	}
	if !maps.Equal(actual, expected) {
		return lock{}, fmt.Errorf("files or checksums under %s do not match %s", overlayDir, lockPath)
	}
	return current, nil
}

func (bundle overlayBundle) pin(spec []byte) (lock, map[string][]byte, error) {
	if bundle.Version != 1 || !revisionPattern.MatchString(bundle.C1Revision) ||
		!checksumPattern.MatchString(bundle.SourceSHA256) || bundle.APIGWVersion == "" ||
		len(spec) == 0 || bundle.Overlays == nil {
		return lock{}, nil, fmt.Errorf("invalid Insulator bundle metadata")
	}
	next := lock{
		Version: 1, C1Revision: bundle.C1Revision, SourceSHA256: bundle.SourceSHA256,
		APIGWVersion: bundle.APIGWVersion, OpenAPISHA256: checksum(spec),
		Overlays: make([]overlayFile, 0, len(bundle.Overlays)),
	}
	overlayPaths := make(map[string]string, len(bundle.Overlays))
	contents := make(map[string][]byte, len(bundle.Overlays))
	for _, item := range bundle.Overlays {
		if err := addOverlay(overlayPaths, item.overlayFile); err != nil {
			return lock{}, nil, err
		}
		if len(item.Content) == 0 {
			return lock{}, nil, fmt.Errorf("overlay content must be a nonempty object for %s", item.Path)
		}
		// Match C1's canonical YAML encoding, with sorted map keys and
		// action order preserved, regardless of the bundle's wire format.
		content, err := yaml.Marshal(item.Content)
		if err != nil {
			return lock{}, nil, fmt.Errorf("encode canonical YAML for %s: %w", item.Path, err)
		}
		if checksum(content) != item.SHA256 {
			return lock{}, nil, fmt.Errorf("bundle checksum mismatch for %s", item.Path)
		}
		contents[item.Path] = content
		next.Overlays = append(next.Overlays, item.overlayFile)
	}
	sort.Slice(next.Overlays, func(i, j int) bool { return next.Overlays[i].Path < next.Overlays[j].Path })
	return next, contents, nil
}

func (current lock) sameInputs(next lock) bool {
	return current.OpenAPISHA256 == next.OpenAPISHA256 && current.APIGWVersion == next.APIGWVersion &&
		slices.Equal(current.Overlays, next.Overlays)
}

func adopt(root string, current lock, spec []byte, bundle overlayBundle) (bool, error) {
	next, contents, err := bundle.pin(spec)
	if err != nil {
		return false, err
	}
	if current.C1Revision != "" && current.sameInputs(next) {
		return false, nil
	}
	overlayPaths := make(map[string]bool, len(next.Overlays))
	for _, item := range next.Overlays {
		overlayPaths[item.Path] = true
		if err := writeFile(filepath.Join(root, overlayDir, item.Path), contents[item.Path]); err != nil {
			return false, err
		}
	}
	for _, item := range current.Overlays {
		if !overlayPaths[item.Path] {
			if err := os.Remove(filepath.Join(root, overlayDir, item.Path)); err != nil {
				return false, err
			}
		}
	}
	data, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return false, err
	}
	if err := writeFile(filepath.Join(root, specPath), spec); err != nil {
		return false, err
	}
	return true, writeFile(filepath.Join(root, lockPath), append(data, '\n'))
}

func refresh(root string, current lock, expectedRevision string, optional bool) error {
	spec, bundle, err := fetchInputs(insulatorSpec, insulatorBundle)
	if err != nil {
		var status *downloadStatusError
		if optional && errors.As(err, &status) &&
			(status.code == http.StatusNotFound || status.code == http.StatusServiceUnavailable) {
			fmt.Println("Waiting for a Terraform OpenAPI bundle on Insulator.")
			return nil
		}
		return err
	}
	if expectedRevision != "" && bundle.C1Revision != expectedRevision {
		return fmt.Errorf("deployed revision from Insulator is %s, expected %s", bundle.C1Revision, expectedRevision)
	}
	changed, err := adopt(root, current, spec, bundle)
	if err == nil && changed {
		fmt.Printf("Pinned the deployed Insulator spec and %d companion overlays from %s.\n", len(bundle.Overlays), bundle.C1Revision)
	}
	return err
}

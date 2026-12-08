package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

const insulatorSpec = "https://insulator.conductor.one/api/v1/openapi.yaml"
const buildkitePipeline = "https://api.buildkite.com/v2/organizations/conductorone/pipelines/c1"
const bundleArtifact = "artifacts/terraform-overlay-bundle.json"
const maxDownload = 16 * 1024 * 1024

var revisionPattern = regexp.MustCompile(`^[a-f0-9]{40}$`)
var checksumPattern = regexp.MustCompile(`^[a-f0-9]{64}$`)
var overlayPattern = regexp.MustCompile(`^c1/(api|webhooks)/([a-zA-Z0-9_-]+/)*[a-zA-Z0-9_.-]+\.terraform(_entity)?_overlay\.yaml$`)

type overlayFile struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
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
	overlayFile
	Content string `json:"content"`
}

type overlayBundle struct {
	Version      int             `json:"version"`
	C1Revision   string          `json:"c1_revision"`
	APIGWVersion string          `json:"apigw_version"`
	SourceSHA256 string          `json:"source_sha256"`
	Overlays     []bundleOverlay `json:"overlays"`
}

type deployedSpec struct {
	revision string
	source   string
	body     []byte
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
		if req.URL.Host != via[0].URL.Host {
			req.Header.Del("Authorization")
		}
		return nil
	},
}

func download(address, token string, limit int64) ([]byte, http.Header, error) {
	req, err := http.NewRequest(http.MethodGet, address, nil)
	if err != nil {
		return nil, nil, err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := httpClient.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, nil, fmt.Errorf("%s returned HTTP %d", req.URL.Host, response.StatusCode)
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

func fetchDeployedSpec() (deployedSpec, error) {
	data, headers, err := download(insulatorSpec, "", maxDownload)
	return deployedSpec{
		revision: headers.Get("X-ConductorOne-Revision"),
		source:   headers.Get("X-ConductorOne-OpenAPI-Source-SHA256"),
		body:     data,
	}, err
}

func buildkiteJSON(address, token string, value any) error {
	data, _, err := download(address, token, maxDownload)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, value)
}

func fetchBundle(revision, token string) (*overlayBundle, error) {
	var builds []struct {
		Branch string `json:"branch"`
		Commit string `json:"commit"`
		Number int    `json:"number"`
	}
	query := url.Values{"branch": {"main"}, "commit": {revision}, "state": {"passed"}, "per_page": {"10"}}
	if err := buildkiteJSON(buildkitePipeline+"/builds?"+query.Encode(), token, &builds); err != nil {
		return nil, err
	}
	for _, build := range builds {
		if build.Commit != revision || build.Branch != "main" {
			continue
		}
		prefix := fmt.Sprintf("%s/builds/%d/", buildkitePipeline, build.Number)
		var artifacts []struct {
			Path        string `json:"path"`
			State       string `json:"state"`
			DownloadURL string `json:"download_url"`
		}
		for page := 1; ; page++ {
			if err := buildkiteJSON(fmt.Sprintf("%sartifacts?per_page=100&page=%d", prefix, page), token, &artifacts); err != nil {
				return nil, err
			}
			for _, artifact := range artifacts {
				if artifact.Path != bundleArtifact || artifact.State != "finished" {
					continue
				}
				if !strings.HasPrefix(artifact.DownloadURL, prefix) {
					return nil, fmt.Errorf("unexpected Buildkite artifact URL")
				}
				var bundle overlayBundle
				if err := buildkiteJSON(artifact.DownloadURL, token, &bundle); err != nil {
					return nil, err
				}
				return &bundle, nil
			}
			if len(artifacts) < 100 {
				break
			}
		}
	}
	return nil, nil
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

func adopt(root string, current lock, deployed deployedSpec, bundle overlayBundle) (bool, error) {
	if bundle.Version != 1 || bundle.C1Revision != deployed.revision ||
		bundle.SourceSHA256 != deployed.source || bundle.APIGWVersion == "" {
		return false, fmt.Errorf("the bundle does not match the OpenAPI source deployed to Insulator")
	}
	next := lock{
		Version: 1, C1Revision: deployed.revision, SourceSHA256: deployed.source,
		APIGWVersion: bundle.APIGWVersion, OpenAPISHA256: checksum(deployed.body),
		Overlays: make([]overlayFile, 0, len(bundle.Overlays)),
	}
	overlayPaths := make(map[string]string, len(bundle.Overlays))
	for _, item := range bundle.Overlays {
		if err := addOverlay(overlayPaths, item.overlayFile); err != nil {
			return false, err
		}
		if checksum([]byte(item.Content)) != item.SHA256 {
			return false, fmt.Errorf("bundle checksum mismatch for %s", item.Path)
		}
		next.Overlays = append(next.Overlays, item.overlayFile)
	}
	sort.Slice(next.Overlays, func(i, j int) bool { return next.Overlays[i].Path < next.Overlays[j].Path })
	previousPaths := make(map[string]string, len(current.Overlays))
	for _, item := range current.Overlays {
		previousPaths[item.Path] = item.SHA256
	}
	if current.C1Revision != "" && current.OpenAPISHA256 == next.OpenAPISHA256 &&
		current.APIGWVersion == next.APIGWVersion && maps.Equal(previousPaths, overlayPaths) {
		return false, nil
	}
	for _, item := range bundle.Overlays {
		if err := writeFile(filepath.Join(root, overlayDir, item.Path), []byte(item.Content)); err != nil {
			return false, err
		}
	}
	for _, item := range current.Overlays {
		if _, keep := overlayPaths[item.Path]; !keep {
			if err := os.Remove(filepath.Join(root, overlayDir, item.Path)); err != nil {
				return false, err
			}
		}
	}
	data, err := json.MarshalIndent(next, "", "  ")
	if err != nil {
		return false, err
	}
	if err := writeFile(filepath.Join(root, specPath), deployed.body); err != nil {
		return false, err
	}
	return true, writeFile(filepath.Join(root, lockPath), append(data, '\n'))
}

func refresh(root string, current lock, bundlePath, expectedRevision string, optional bool) error {
	deployed, err := fetchDeployedSpec()
	if err != nil {
		return err
	}
	if !revisionPattern.MatchString(deployed.revision) || !checksumPattern.MatchString(deployed.source) {
		if optional {
			fmt.Println("Waiting for Insulator to publish OpenAPI revision headers.")
			return nil
		}
		return fmt.Errorf("missing attested revision and source checksum from Insulator")
	}
	if expectedRevision != "" && deployed.revision != expectedRevision {
		return fmt.Errorf("deployed revision from Insulator is %s, expected %s", deployed.revision, expectedRevision)
	}
	if current.C1Revision == deployed.revision && current.OpenAPISHA256 == checksum(deployed.body) && bundlePath == "" {
		fmt.Println("The deployed spec is already pinned.")
		return nil
	}
	var bundle *overlayBundle
	if bundlePath != "" {
		bundle = &overlayBundle{}
		if err := readJSON(bundlePath, bundle); err != nil {
			return err
		}
	} else {
		token := os.Getenv("C1_BUILDKITE_READ_TOKEN")
		if token == "" {
			return fmt.Errorf("set C1_BUILDKITE_READ_TOKEN or pass a local bundle")
		}
		bundle, err = fetchBundle(deployed.revision, token)
		if err != nil {
			return err
		}
	}
	if bundle == nil {
		if optional {
			fmt.Printf("Waiting for a successful C1 Buildkite bundle for %s.\n", deployed.revision)
			return nil
		}
		return fmt.Errorf("no Buildkite bundle available for %s", deployed.revision)
	}
	changed, err := adopt(root, current, deployed, *bundle)
	if err == nil && changed {
		fmt.Printf("Pinned the deployed Insulator spec and %d companion overlays from %s.\n", len(bundle.Overlays), deployed.revision)
	}
	return err
}

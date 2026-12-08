package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

var speakeasyVersion = regexp.MustCompile(`(?m)^speakeasyVersion:\s*([0-9]+\.[0-9]+\.[0-9]+)\s*$`)

func installSpeakeasy(root, destination string) error {
	workflow, err := os.ReadFile(filepath.Join(root, ".speakeasy/workflow.yaml"))
	if err != nil {
		return err
	}
	match := speakeasyVersion.FindSubmatch(workflow)
	if match == nil {
		return fmt.Errorf("the Speakeasy workflow must pin an exact CLI version")
	}
	if runtime.GOOS != "linux" || (runtime.GOARCH != "amd64" && runtime.GOARCH != "arm64") {
		return fmt.Errorf("automatic Speakeasy installation is unavailable on %s/%s", runtime.GOOS, runtime.GOARCH)
	}
	release := "https://github.com/speakeasy-api/speakeasy/releases/download/v" + string(match[1]) + "/"
	asset := "speakeasy_linux_" + runtime.GOARCH + ".zip"
	sums, _, err := download(release+"checksums.txt", "", 64*1024)
	if err != nil {
		return err
	}
	var expected string
	for _, line := range strings.Split(string(sums), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[1] == asset {
			expected = fields[0]
			break
		}
	}
	archive, _, err := download(release+asset, "", 128*1024*1024)
	if err != nil {
		return err
	}
	if checksum(archive) != expected {
		return fmt.Errorf("checksum mismatch for %s", asset)
	}
	files, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return err
	}
	binary, err := files.Open("speakeasy")
	if err != nil {
		return err
	}
	defer func() { _ = binary.Close() }()
	data, err := io.ReadAll(binary)
	if err != nil {
		return err
	}
	target := filepath.Join(destination, "speakeasy")
	if err := writeFile(target, data); err != nil {
		return err
	}
	return os.Chmod(target, 0o755)
}

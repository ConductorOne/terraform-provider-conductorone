// Command specinputs refreshes and prepares the provider's pinned OpenAPI input.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

const specPath = "openapi.yaml"
const appliedPath = "openapi-applied.yaml"
const lockPath = "openapi-source.lock.json"
const overlayDir = "c1-overlays"

func writeFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".spec-input-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	_, writeErr := tmp.Write(data)
	modeErr := tmp.Chmod(0o644)
	if err := errors.Join(writeErr, modeErr, tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func runCommand(program string, args ...string) error {
	command := exec.Command(program, args...)
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	return command.Run()
}

func prepare(root string, inputs lock) ([]byte, error) {
	scratch, err := os.MkdirTemp("", "terraform-spec-")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(scratch) }()
	intermediate := filepath.Join(scratch, "provider.yaml")
	if err := runCommand("speakeasy", "overlay", "apply", "-s", filepath.Join(root, specPath), "-o", filepath.Join(root, "overlay.yaml"), "--out", intermediate); err != nil {
		return nil, fmt.Errorf("apply provider overlay: %w", err)
	}
	if len(inputs.Overlays) == 0 {
		return os.ReadFile(intermediate)
	}
	args := []string{"-spec", intermediate}
	for _, item := range inputs.Overlays {
		args = append(args, filepath.Join(root, overlayDir, item.Path))
	}
	tool := filepath.Join(root, "bin", "tfoverlay")
	if err := runCommand(tool, append([]string{"validate"}, args...)...); err != nil {
		return nil, fmt.Errorf("validate companion overlays: %w", err)
	}
	final := filepath.Join(scratch, "prepared.yaml")
	if err := runCommand(tool, append([]string{"apply", "-o", final}, args...)...); err != nil {
		return nil, fmt.Errorf("apply companion overlays: %w", err)
	}
	return os.ReadFile(final)
}

func run(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: specinputs <refresh|prepare|check|verify|verify-deployed|install-speakeasy>")
	}
	root, err := os.Getwd()
	if err != nil {
		return err
	}
	if args[0] == "install-speakeasy" {
		if len(args) != 2 {
			return fmt.Errorf("usage: specinputs install-speakeasy DESTINATION")
		}
		return installSpeakeasy(root, args[1])
	}
	current, err := readLock(root)
	if err != nil {
		return err
	}
	switch args[0] {
	case "refresh":
		flags := flag.NewFlagSet("refresh", flag.ContinueOnError)
		revision := flags.String("revision", "", "expected deployed C1 revision")
		optional := flags.Bool("if-available", false, "skip revisions that cannot be imported yet")
		if err := flags.Parse(args[1:]); err != nil {
			return err
		}
		return refresh(root, current, *revision, *optional)
	case "verify":
		return nil
	case "verify-deployed":
		if current.C1Revision == "" {
			return fmt.Errorf("the historical snapshot has no verified Insulator revision; refresh it first")
		}
		spec, bundle, err := fetchInputs(insulatorSpec, insulatorBundle)
		if err != nil {
			return err
		}
		deployed, _, err := bundle.pin(spec)
		if err != nil {
			return err
		}
		if deployed.C1Revision != current.C1Revision || deployed.SourceSHA256 != current.SourceSHA256 ||
			!current.sameInputs(deployed) {
			return fmt.Errorf("the pinned spec and overlays do not match Insulator")
		}
		return nil
	case "prepare", "check":
		data, err := prepare(root, current)
		if err != nil {
			return err
		}
		destination := filepath.Join(root, appliedPath)
		if args[0] == "prepare" {
			return writeFile(destination, data)
		}
		existing, err := os.ReadFile(destination)
		if err != nil {
			return err
		}
		if !bytes.Equal(existing, data) {
			return fmt.Errorf("%s is stale; run make prepare-spec or make gen", appliedPath)
		}
		return nil
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func readJSON(path string, value any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, value)
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "spec inputs:", err)
		os.Exit(1)
	}
}

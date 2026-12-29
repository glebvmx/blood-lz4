// Copyright 2026 Gleb Orlioglo (glebvmx)
// SPDX-License-Identifier: Apache-2.0

// Command rattlesetup builds the pinned Rattle comparison runner.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
)

const (
	rattleCommit = "3237c1496bb7566637d2bacf51c67d8c984d4e56"
	compilerHash = "f33002fbf311d44a0c1d4df229dbcbed5bdb06e401a992fb12f615fdc35747e0"

	// The v0.1.5 release contains the source tree at 5fdfae7de9def70c0ff9131015d52b8feb4e4057.
	libraryRelease = "https://github.com/glebvmx/rattle-rnd/releases/download/v0.1.5/rattle_lz4_block-0.1.5.tar.gz"
	libraryHash    = "bf1fa61d833a95829ea82f4f4b0f98b2a9881d53ee5d7588972c68b6361b1b0c"
	rattleSource   = "https://codeload.github.com/anthropics/rattle/tar.gz/" + rattleCommit
	rattleHash     = "4e5d430bc3da0ac290af65d97899923e08cb2941e95258d198666c8b752446f0"
	compilerDeb    = "https://github.com/glebvmx/rattle-rnd/releases/download/compiler-0.1.0-git3237c1496/rattle_0.1.0%2Bgit3237c1496-1_amd64.deb"
	debHash        = "172a04715f6b81da1eb25130a6d928dc976da7d3830767499f71b110fd500505"
	bazelRelease   = "https://releases.bazel.build/9.3.1/release/bazel-9.3.1-linux-x86_64"
	bazelHash      = "7f775b54bbec487efaf0f49ccda1d2ed02cd34f582edfdd6aeeec76e39ef585c"
)

type dependency struct {
	name string
	url  string
	hash string
	mode os.FileMode
}

func main() {
	if err := setup(); err != nil {
		fmt.Fprintln(os.Stderr, "rattlesetup:", err)
		os.Exit(1)
	}
}

func setup() error {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		return errors.New("the pinned Rattle compiler requires Linux amd64 with AVX2")
	}
	root, err := os.Getwd()
	if err != nil {
		return err
	}
	runner := filepath.Join(root, "bench", "rattle")
	if _, err := os.Stat(filepath.Join(runner, "BUILD.bazel")); err != nil {
		return fmt.Errorf("run from the repository root: %w", err)
	}
	work := filepath.Join(root, ".work", "rattle")
	if err := os.MkdirAll(work, 0755); err != nil {
		return err
	}
	lock, err := os.OpenFile(filepath.Join(work, "setup.lock"), os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}

	client := &http.Client{Timeout: 10 * time.Minute}
	for _, dep := range []dependency{
		{"rattle_lz4_block-0.1.5.tar.gz", libraryRelease, libraryHash, 0644},
		{"toolchain.tar.gz", rattleSource, rattleHash, 0644},
		{"compiler.deb", compilerDeb, debHash, 0644},
		{"bazel", bazelRelease, bazelHash, 0755},
	} {
		if err := fetch(client, filepath.Join(work, dep.name), dep); err != nil {
			return fmt.Errorf("%s: %w", dep.name, err)
		}
	}

	workspace := filepath.Join(work, "workspace")
	toolchain := filepath.Join(work, "toolchain")
	compiler := filepath.Join(work, "compiler")
	for _, dir := range []string{workspace, toolchain, compiler} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}

	// Re-extract the pinned input files so later runs also see the verified bytes.
	if err := unpack(work, "rattle_lz4_block-0.1.5.tar.gz", workspace); err != nil {
		return err
	}
	if err := unpack(work, "toolchain.tar.gz", toolchain); err != nil {
		return err
	}
	if err := command(work, "dpkg-deb", "-x", "compiler.deb", compiler); err != nil {
		return err
	}
	compilerBinary := filepath.Join(compiler, "usr", "bin", "rattle")
	if err := verify(compilerBinary, compilerHash); err != nil {
		return err
	}
	toolchainModule := filepath.Join(toolchain, "rattle")
	if err := copyFile(compilerBinary, filepath.Join(toolchainModule, "build", "rattle"), 0755); err != nil {
		return err
	}
	toolchainLink := filepath.Join(workspace, "vendor", "rattle")
	if err := os.MkdirAll(filepath.Dir(toolchainLink), 0755); err != nil {
		return err
	}
	if err := os.Symlink(toolchainModule, toolchainLink); err != nil {
		link, readErr := os.Readlink(toolchainLink)
		if readErr != nil || link != toolchainModule {
			return fmt.Errorf("unexpected Rattle vendor path: %w", err)
		}
	}

	// Add a benchmark package to the extracted workspace while preserving the
	// released library sources, Bazel module and registry lockfile.
	const packageName = "blood_lz4_runner"
	for _, file := range []string{"BUILD.bazel", "src/main.rt", "proofs/Lib.antt"} {
		if err := copyFile(filepath.Join(runner, file), filepath.Join(workspace, packageName, file), 0644); err != nil {
			return err
		}
	}
	if err := command(workspace, filepath.Join(work, "bazel"),
		"--nosystem_rc", "--nohome_rc", "--output_user_root="+filepath.Join(work, "bazel-cache"),
		"build", "--lockfile_mode=error", "//"+packageName+":runner"); err != nil {
		return err
	}
	return copyFile(filepath.Join(workspace, "bazel-bin", packageName, "runner"), filepath.Join(root, "bin", "rattle"), 0755)
}

func command(dir, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w", filepath.Base(name), err)
	}
	return nil
}

func unpack(dir, archive, dest string) error {
	return command(dir, "tar", "-xzf", archive, "--strip-components=1", "-C", dest)
}

func fetch(client *http.Client, path string, dep dependency) error {
	if err := verify(path, dep.hash); !errors.Is(err, os.ErrNotExist) {
		return err
	}
	response, err := client.Get(dep.url)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("download %s: %s", dep.url, response.Status)
	}
	return install(path, dep.mode, response.Body, dep.hash)
}

func verify(path, want string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	digest := sha256.New()
	if _, err := io.Copy(digest, file); err != nil {
		return err
	}
	if got := hex.EncodeToString(digest.Sum(nil)); got != want {
		return fmt.Errorf("SHA-256 mismatch for %s: got %s, want %s", path, got, want)
	}
	return nil
}

func copyFile(src, dest string, mode os.FileMode) error {
	input, err := os.Open(src)
	if err != nil {
		return err
	}
	defer input.Close()
	return install(dest, mode, input, "")
}

func install(path string, mode os.FileMode, input io.Reader, wantHash string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".rattle-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	if _, err := io.Copy(tmp, input); err != nil {
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if wantHash != "" {
		if err := verify(tmp.Name(), wantHash); err != nil {
			return err
		}
	}
	return os.Rename(tmp.Name(), path)
}

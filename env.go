package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

var Env = GetEnv()

// GO Environment
var (
	GOVER   = GoVer()
	GOROOT  = Env["GOROOT"]
	GOBIN   = Env["GOBIN"]
	GOPATH  = Env["GOPATH"]
	GOPROXY = Env["GOPROXY"]
	GOMOD   = Env["GOMOD"]
)

// GoVer returns the go version.
func GoVer() string {
	cmd := exec.Command("go", "version")
	cmd.Env = os.Environ()
	buf := &bytes.Buffer{}
	cmd.Stdout = buf
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}

	return strings.TrimSpace(buf.String())
}

// GetEnv returns the Go environment values shown in build diagnostics.
func GetEnv() map[string]string {
	cmd := exec.Command("go", "env", "-json", "GOROOT", "GOBIN", "GOPATH", "GOPROXY", "GOMOD")
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return nil
	}

	var env map[string]string
	if err := json.Unmarshal(out, &env); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return nil
	}
	return env
}

// SetVer gets the version of the repository containing dir. An empty
// result means Git is unavailable or the directory has no Git revision.
func SetVer(dir string) {
	cmd := exec.Command("git", "describe", "--tags", "--always", "--dirty")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return
	}
	if ver := strings.TrimSpace(string(out)); ver != "" {
		version = ver
	}
}

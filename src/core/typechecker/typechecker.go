package typechecker

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

const compilerNotFoundMessage = "TypeScript compiler not found.\n\nInstall it with:\n\n  npm install -D typescript"

type commandSpec struct {
	name string
	args []string
}

// Check runs the project's TypeScript compiler without emitting JavaScript.
// A project-local compiler is preferred, with a global tsc used as fallback.
func Check(projectPath string) error {
	projectDir, err := filepath.Abs(projectPath)
	if err != nil {
		return fmt.Errorf("resolve TypeScript project directory %q: %w", projectPath, err)
	}

	compilerPath, err := resolveCompiler(projectDir, exec.LookPath, runtime.GOOS)
	if err != nil {
		return err
	}

	command := makeCommand(compilerPath, runtime.GOOS)
	cmd := exec.Command(command.name, command.args...)
	cmd.Dir = projectDir
	output, runErr := cmd.CombinedOutput()
	if runErr == nil {
		// TypeScript can print informational output on success; jspackr stays quiet.
		return nil
	}

	if diagnostics := strings.TrimSpace(string(output)); diagnostics != "" {
		return errors.New(diagnostics)
	}
	return fmt.Errorf("TypeScript compiler failed: %w", runErr)
}

func resolveCompiler(projectDir string, lookPath func(string) (string, error), goos string) (string, error) {
	localNames := []string{"tsc"}
	if goos == "windows" {
		localNames = []string{"tsc.cmd", "tsc.exe"}
	}

	// Search the project and its parent directories like Node package resolution,
	// so nested workspaces can use a compiler installed at the repository root.
	for dir := projectDir; ; dir = filepath.Dir(dir) {
		for _, name := range localNames {
			candidate := filepath.Join(dir, "node_modules", ".bin", name)
			info, err := os.Stat(candidate)
			if err == nil && !info.IsDir() {
				return candidate, nil
			}
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				return "", fmt.Errorf("inspect local TypeScript compiler %q: %w", candidate, err)
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
	}

	global, err := lookPath("tsc")
	if err == nil {
		return global, nil
	}
	if errors.Is(err, exec.ErrNotFound) {
		return "", errors.New(compilerNotFoundMessage)
	}
	return "", fmt.Errorf("find global TypeScript compiler: %w", err)
}

func makeCommand(compilerPath, goos string) commandSpec {
	args := []string{"--noEmit", "--project", "."}
	if goos == "windows" {
		ext := strings.ToLower(filepath.Ext(compilerPath))
		if ext == ".cmd" || ext == ".bat" {
			comspec := os.Getenv("ComSpec")
			if comspec == "" {
				comspec = "cmd.exe"
			}
			return commandSpec{
				name: comspec,
				args: append([]string{"/d", "/c", "call", compilerPath}, args...),
			}
		}
	}
	return commandSpec{name: compilerPath, args: args}
}

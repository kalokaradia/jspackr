package typechecker

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestCheckValidFixture(t *testing.T) {
	project := filepath.Join("..", "..", "..", "tests", "fixtures", "ts-valid")
	if err := Check(project); err != nil {
		t.Fatalf("Check() error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(project, "index.js")); !os.IsNotExist(err) {
		t.Fatalf("tsc emitted JavaScript despite --noEmit (stat error: %v)", err)
	}
}

func TestCheckPreservesTypeScriptDiagnostics(t *testing.T) {
	err := Check(filepath.Join("..", "..", "..", "tests", "fixtures", "ts-type-error"))
	if err == nil {
		t.Fatal("Check() error = nil, want type error")
	}
	if !strings.Contains(err.Error(), "TS2322") || !strings.Contains(err.Error(), "index.ts") {
		t.Fatalf("Check() error does not contain TypeScript diagnostics: %v", err)
	}
	if strings.TrimSpace(err.Error()) == "exit status 1" {
		t.Fatalf("Check() returned only the process status: %v", err)
	}
}

func TestCheckFallsBackToGlobalCompiler(t *testing.T) {
	project := t.TempDir()
	globalDir := t.TempDir()
	compilerName := "tsc"
	contents := "#!/bin/sh\nexit 0\n"
	permissions := os.FileMode(0o700)
	if runtime.GOOS == "windows" {
		compilerName = "tsc.cmd"
		contents = "@echo off\r\n@exit /b 0\r\n"
		permissions = 0o600
	}
	if err := os.WriteFile(filepath.Join(globalDir, compilerName), []byte(contents), permissions); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", globalDir)

	if err := Check(project); err != nil {
		t.Fatalf("Check() did not use global compiler: %v", err)
	}
}

func TestResolveCompilerPrefersLocalOverGlobal(t *testing.T) {
	project := t.TempDir()
	local := installFakeCompiler(t, project, runtime.GOOS)
	globalLookups := 0
	got, err := resolveCompiler(project, func(string) (string, error) {
		globalLookups++
		return "global-tsc", nil
	}, runtime.GOOS)
	if err != nil {
		t.Fatal(err)
	}
	if got != local {
		t.Fatalf("resolveCompiler() = %q, want local compiler %q", got, local)
	}
	if globalLookups != 0 {
		t.Fatalf("global compiler lookup called %d times, want 0", globalLookups)
	}
}

func TestResolveCompilerFallsBackToGlobal(t *testing.T) {
	project := t.TempDir()
	got, err := resolveCompiler(project, func(name string) (string, error) {
		if name != "tsc" {
			t.Fatalf("global lookup name = %q, want tsc", name)
		}
		return filepath.Join("global", "tsc"), nil
	}, runtime.GOOS)
	if err != nil {
		t.Fatal(err)
	}
	if got != filepath.Join("global", "tsc") {
		t.Fatalf("resolveCompiler() = %q, want global tsc", got)
	}
}

func TestResolveCompilerNotFoundMessage(t *testing.T) {
	_, err := resolveCompiler(t.TempDir(), func(string) (string, error) {
		return "", &exec.Error{Name: "tsc", Err: exec.ErrNotFound}
	}, runtime.GOOS)
	if err == nil || err.Error() != compilerNotFoundMessage {
		t.Fatalf("resolveCompiler() error = %v, want %q", err, compilerNotFoundMessage)
	}
}

func TestCheckReportsMissingLocalAndGlobalCompiler(t *testing.T) {
	project := t.TempDir()
	pathDir := t.TempDir()
	t.Setenv("PATH", pathDir)
	err := Check(project)
	if err == nil || err.Error() != compilerNotFoundMessage {
		t.Fatalf("Check() error = %v, want %q", err, compilerNotFoundMessage)
	}
}

func TestMakeCommandUsesWindowsBatchLauncher(t *testing.T) {
	got := makeCommand(`C:\project\node_modules\.bin\tsc.cmd`, "windows")
	if got.name != "cmd.exe" && !strings.EqualFold(filepath.Base(got.name), "cmd.exe") {
		t.Fatalf("command name = %q, want cmd.exe", got.name)
	}
	want := []string{"/d", "/c", "call", `C:\project\node_modules\.bin\tsc.cmd`, "--noEmit", "--project", "."}
	if len(got.args) != len(want) {
		t.Fatalf("command args = %#v, want %#v", got.args, want)
	}
	for i := range want {
		if got.args[i] != want[i] {
			t.Fatalf("command args = %#v, want %#v", got.args, want)
		}
	}
}

func TestCheckSuppressesSuccessfulCompilerOutput(t *testing.T) {
	project := t.TempDir()
	compiler := installFakeCompiler(t, project, runtime.GOOS)
	if runtime.GOOS == "windows" {
		if err := os.WriteFile(compiler, []byte("@echo TypeScript compiler help output\r\n@exit /b 0\r\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	} else {
		if err := os.WriteFile(compiler, []byte("#!/bin/sh\necho TypeScript compiler help output\nexit 0\n"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := Check(project); err != nil {
		t.Fatalf("Check() error = %v", err)
	}
}

func installFakeCompiler(t *testing.T, project, goos string) string {
	t.Helper()
	name := "tsc"
	if goos == "windows" {
		name = "tsc.cmd"
	}
	path := filepath.Join(project, "node_modules", ".bin", name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if goos == "windows" {
		if err := os.WriteFile(path, []byte("@echo off\r\n@exit /b 0\r\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	} else {
		if err := os.WriteFile(path, []byte("#!/bin/sh\nexit 0\n"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	return path
}

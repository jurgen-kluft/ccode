package clay

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunClayAppHelp(t *testing.T) {
	dir := t.TempDir()
	helpContent := "# Clay help\n\nGenerated reference.\n"
	if err := os.WriteFile(filepath.Join(dir, "clay-help.md"), []byte(helpContent), 0o644); err != nil {
		t.Fatal(err)
	}

	for _, command := range []string{"help", "-h", "--help"} {
		t.Run(command, func(t *testing.T) {
			var stdout bytes.Buffer
			var stderr bytes.Buffer
			status := RunClayApp(nil, []string{command}, &stdout, &stderr, filepath.Join(dir, "clay.exe"))
			if status != 0 {
				t.Fatalf("RunClayApp() status = %d, stderr = %q", status, stderr.String())
			}
			if stdout.String() != helpContent {
				t.Fatalf("RunClayApp() stdout = %q, want %q", stdout.String(), helpContent)
			}
			if stderr.Len() != 0 {
				t.Fatalf("RunClayApp() stderr = %q", stderr.String())
			}
		})
	}
}

func TestRunClayAppErrors(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{name: "missing command", want: "missing command"},
		{name: "unknown command", args: []string{"unknown"}, want: "unknown command"},
		{name: "command help", args: []string{"build", "--help"}, want: "flag: help requested"},
		{name: "unexpected argument", args: []string{"version", "--help"}, want: "does not accept argument"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var stdout bytes.Buffer
			var stderr bytes.Buffer
			status := RunClayApp(nil, test.args, &stdout, &stderr, filepath.Join(t.TempDir(), "clay.exe"))
			if status == 0 {
				t.Fatalf("RunClayApp() status = 0, stderr = %q", stderr.String())
			}
			if !strings.Contains(stderr.String(), test.want) {
				t.Fatalf("RunClayApp() stderr = %q, want substring %q", stderr.String(), test.want)
			}
			if stdout.Len() != 0 {
				t.Fatalf("RunClayApp() stdout = %q", stdout.String())
			}
		})
	}
}

func TestRunClayAppHelpMissingSidecar(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	dir := t.TempDir()
	status := RunClayApp(nil, []string{"help"}, &stdout, &stderr, filepath.Join(dir, "clay.exe"))
	if status == 0 {
		t.Fatal("RunClayApp() status = 0")
	}
	if !strings.Contains(stderr.String(), filepath.Join(dir, "clay-help.md")) {
		t.Fatalf("RunClayApp() stderr = %q", stderr.String())
	}
}

func TestCommandParsers(t *testing.T) {
	port, baud, err := ParsePortAndBaud([]string{"-p", "COM4", "-b", "921600"})
	if err != nil || port != "COM4" || baud != 921600 {
		t.Fatalf("ParsePortAndBaud() = %q, %d, %v", port, baud, err)
	}

	arch, board, max, err := ParseArchBoardNameAndMax([]string{"--arch", "esp32", "--board", "esp32s3", "--max", "5"})
	if err != nil || arch != "esp32" || board != "esp32s3" || max != 5 {
		t.Fatalf("ParseArchBoardNameAndMax() = %q, %q, %d, %v", arch, board, max, err)
	}

	arch, board, err = ParseArchAndBoardName([]string{"--arch", "esp8266", "--board", "generic"})
	if err != nil || arch != "esp8266" || board != "generic" {
		t.Fatalf("ParseArchAndBoardName() = %q, %q, %v", arch, board, err)
	}

	if _, _, err := ParsePortAndBaud([]string{"--unknown"}); err == nil {
		t.Fatal("ParsePortAndBaud() accepted an unknown flag")
	}
	if _, _, err := ParsePortAndBaud([]string{"extra"}); err == nil {
		t.Fatal("ParsePortAndBaud() accepted a positional argument")
	}
	if err := ParseProjectNameAndConfig(NewApp(nil), []string{"--unknown"}); err == nil {
		t.Fatal("ParseProjectNameAndConfig() accepted an unknown flag")
	}
}

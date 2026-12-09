package ide_generators

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	corepkg "github.com/jurgen-kluft/go-core"
)

func TestWriteClayHelp(t *testing.T) {
	dir := t.TempDir()
	if err := writeClayHelp(dir); err != nil {
		t.Fatalf("writeClayHelp() error = %v", err)
	}

	data, err := os.ReadFile(filepath.Join(dir, "clay-help.md"))
	if err != nil {
		t.Fatal(err)
	}
	content := string(data)
	for _, expected := range []string{
		"# Clay command-line reference",
		"clay help",
		"clay generate",
		"clay build-info",
		"clay monitor",
		"clay list-libraries",
		"clay identify",
		"clay list-boards",
		"clay list-flash-sizes",
		"clay board-info",
		"clay version",
		"clay.json",
		"debug-dev-test",
		"debug-dev",
		"release-dev-test",
		"release-dev",
	} {
		if !strings.Contains(content, expected) {
			t.Errorf("clay-help.md does not contain %q", expected)
		}
	}

	buildIndex := strings.Index(content, "~~~text\nclay build\n~~~")
	explicitBuildIndex := strings.Index(content, "~~~text\nclay build --build debug-dev-test\n~~~")
	cleanIndex := strings.Index(content, "~~~text\nclay clean\n~~~")
	configurationsIndex := strings.Index(content, "## Build configurations")
	if buildIndex < 0 || explicitBuildIndex <= buildIndex || cleanIndex <= explicitBuildIndex || configurationsIndex <= cleanIndex {
		t.Error("common build and clean commands must precede the configuration reference")
	}

	arduinoIndex := strings.Index(content, "\n## Arduino")
	if arduinoIndex < 0 || strings.LastIndex(content, "\n## ") != arduinoIndex {
		t.Error("Arduino content must be grouped in the final section")
	}
	if arduinoIndex >= 0 {
		for _, arduinoOnly := range []string{"arduino", "--board", "esp32", "esp8266"} {
			if strings.Contains(content[:arduinoIndex], arduinoOnly) {
				t.Errorf("Arduino-specific reference %q appears before the Arduino section", arduinoOnly)
			}
		}
	}
}

func TestGenerateMainPropagatesExitStatus(t *testing.T) {
	generator := &ClayGenerator{Workspace: &Workspace{WorkspaceName: "example"}}
	out := corepkg.NewLineWriter(corepkg.IndentModeSpaces)
	generator.generateMain(out)

	path := filepath.Join(t.TempDir(), "clay.go")
	if err := out.WriteToFile(path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	content := string(data)
	if !strings.Contains(content, "\"os\"") {
		t.Fatal("generated main does not import os")
	}
	if !strings.Contains(content, "os.Exit(clay.ClayAppMain(cpkg.GetPackage()))") {
		t.Fatal("generated main does not propagate ClayAppMain status")
	}
}

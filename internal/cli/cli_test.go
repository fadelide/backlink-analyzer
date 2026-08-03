package cli

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestNewRootCmd(t *testing.T) {
	cmd := NewRootCmd()
	if cmd.Use != "backlink-analyzer" {
		t.Errorf("Expected Use to be 'backlink-analyzer', got '%s'", cmd.Use)
	}
}

func TestCLIIntegration(t *testing.T) {
	// Create a temporary CSV file
	csvData := `url,target url,anchor,link type,domain rating,spam score
https://example.com,https://target.com,Example,dofollow,50,10`
	tempFile, err := os.CreateTemp("", "backlinks_*.csv")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tempFile.Name())

	_, err = tempFile.WriteString(csvData)
	if err != nil {
		t.Fatalf("Failed to write to temp file: %v", err)
	}
	tempFile.Close()

	// Capture stdout
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	// Run the CLI
	cmd := NewRootCmd()
	cmd.SetArgs([]string{"--file", tempFile.Name(), "--target", "https://target.com"})
	err = cmd.Execute()
	if err != nil {
		t.Fatalf("CLI execution failed: %v", err)
	}

	// Restore stdout
	w.Close()
	os.Stdout = old
	var buf bytes.Buffer
	buf.ReadFrom(r)

	// Check output
	output := buf.String()
	if !strings.Contains(output, "Total Backlinks: 1") {
		t.Errorf("Expected output to contain 'Total Backlinks: 1', got '%s'", output)
	}
}
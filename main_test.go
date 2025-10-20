package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestGeneratorWithStructTags(t *testing.T) {
	// Create a test file with an annotated struct and fields
	testFile := `package main

type Checksum []byte

// @checksum
type NestedStruct struct {
	FieldX string ` + "`" + `checksum:"true"` + "`" + `
}

// @checksum
type TestStruct struct {
	FieldA string ` + "`" + `checksum:"true"` + "`" + `
	FieldB int    ` + "`" + `checksum:"true"` + "`" + `
	FieldC NestedStruct ` + "`" + `checksum:"true"` + "`" + `
	FieldD *NestedStruct ` + "`" + `checksum:"true"` + "`" + `
	FieldE int // not included
	FieldF string ` + "`" + `checksum:"true"` + "`" + `
}

func (s *NestedStruct) CalculateChecksum() Checksum {
	return Checksum([]byte("nested"))
}
`
	err := os.WriteFile("test_types.go", []byte(testFile), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}
	defer os.Remove("test_types.go")
	defer os.Remove("checksum.go")

	// Run the generator
	cmd := exec.Command("go", "run", "main.go", "test_types.go")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Generator failed to run: %v. Output: %s", err, string(output))
	}

	// Check that the generated file exists
	if _, err := os.Stat("checksum.go"); os.IsNotExist(err) {
		t.Fatalf("checksum.go was not generated")
	}

	// Read the generated file and check its content
	content, err := os.ReadFile("checksum.go")
	if err != nil {
		t.Fatalf("Failed to read checksum.go: %v", err)
	}

	// Check for type information and nested calls
	if !strings.Contains(string(content), `fmt.Fprintf(h, "%T:%v", s.FieldA, s.FieldA)`) {
		t.Errorf("Generated file does not include type information for FieldA")
	}
	if !strings.Contains(string(content), `fmt.Fprintf(h, "%T:%v", s.FieldB, s.FieldB)`) {
		t.Errorf("Generated file does not include type information for FieldB")
	}
	if !strings.Contains(string(content), `h.Write(s.FieldC.CalculateChecksum())`) {
		t.Errorf("Generated file does not call the checksum function for FieldC")
	}
	if !strings.Contains(string(content), `h.Write(s.FieldD.CalculateChecksum())`) {
		t.Errorf("Generated file does not call the checksum function for FieldD")
	}
	if strings.Contains(string(content), "FieldE") {
		t.Errorf("Generated file incorrectly includes FieldE")
	}
	if !strings.Contains(string(content), `fmt.Fprintf(h, "%T:%v", s.FieldF, s.FieldF)`) {
		t.Errorf("Generated file does not include type information for FieldF")
	}
}

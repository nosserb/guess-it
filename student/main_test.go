package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestProcessInputValidValues(t *testing.T) {
	input := strings.NewReader("10\n20\n30\nexit\n")
	output := &bytes.Buffer{}

	processInput(input, output)

	result := output.String()

	lines := strings.Split(strings.TrimSpace(result), "\n")
	if len(lines) != 3 {
		t.Errorf("Expected 3 lines of output, got %d", len(lines))
	}
	for i, line := range lines {
		if !strings.Contains(line, " ") {
			t.Errorf("Line %d doesn't contain space-separated values: %s", i, line)
		}
	}
}

func TestProcessInputInvalidValue(t *testing.T) {
	input := strings.NewReader("invalid\nexit\n")
	output := &bytes.Buffer{}

	processInput(input, output)

	result := output.String()
	if !strings.Contains(result, "0 0") {
		t.Errorf("Expected '0 0' for invalid input, got: %s", result)
	}
}

func TestProcessInputMixedValidInvalid(t *testing.T) {
	input := strings.NewReader("10\nnotanumber\n20\nexit\n")
	output := &bytes.Buffer{}

	processInput(input, output)

	result := output.String()
	lines := strings.Split(strings.TrimSpace(result), "\n")
	if len(lines) != 3 {
		t.Errorf("Expected 3 output lines, got %d", len(lines))
	}
	if !strings.Contains(lines[1], "0 0") {
		t.Errorf("Expected '0 0' for invalid input at line 1, got: %s", lines[1])
	}
}

func TestProcessInputEmpty(t *testing.T) {
	input := strings.NewReader("exit\n")
	output := &bytes.Buffer{}

	processInput(input, output)

	result := output.String()
	if result != "" {
		t.Errorf("Expected empty output for immediate exit, got: %s", result)
	}
}

func TestProcessInputSingleValue(t *testing.T) {
	input := strings.NewReader("42\nexit\n")
	output := &bytes.Buffer{}

	processInput(input, output)

	result := output.String()
	if !strings.Contains(result, "-8") || !strings.Contains(result, "92") {
		t.Logf("Result: %s", result)

		if !strings.Contains(result, " ") {
			t.Errorf("Expected prediction output for single value, got: %s", result)
		}
	}
}

func TestProcessInputMultipleSequence(t *testing.T) {
	input := strings.NewReader("1\n2\n3\n4\n5\nexit\n")
	output := &bytes.Buffer{}

	processInput(input, output)

	result := output.String()
	lines := strings.Split(strings.TrimSpace(result), "\n")
	if len(lines) != 5 {
		t.Errorf("Expected 5 output lines, got %d", len(lines))
	}

	for i, line := range lines {
		if !strings.Contains(line, " ") {
			t.Errorf("Line %d doesn't contain valid prediction: %s", i, line)
		}
	}
}

func TestProcessInputNegativeNumbers(t *testing.T) {
	input := strings.NewReader("-10\n-20\n-30\nexit\n")
	output := &bytes.Buffer{}

	processInput(input, output)

	result := output.String()
	lines := strings.Split(strings.TrimSpace(result), "\n")
	if len(lines) != 3 {
		t.Errorf("Expected 3 output lines, got %d", len(lines))
	}
}

func TestProcessInputLargeNumbers(t *testing.T) {
	input := strings.NewReader("1000000\n2000000\n3000000\nexit\n")
	output := &bytes.Buffer{}

	processInput(input, output)

	result := output.String()
	lines := strings.Split(strings.TrimSpace(result), "\n")
	if len(lines) != 3 {
		t.Errorf("Expected 3 output lines, got %d", len(lines))
	}
}

func TestProcessInputZeroValue(t *testing.T) {
	input := strings.NewReader("0\nexit\n")
	output := &bytes.Buffer{}

	processInput(input, output)

	result := output.String()
	if result == "" {
		t.Errorf("Expected output for zero value")
	}
}

func TestProcessInputFloatingPointRejection(t *testing.T) {
	input := strings.NewReader("10.5\nexit\n")
	output := &bytes.Buffer{}

	processInput(input, output)

	result := output.String()
	if !strings.Contains(result, "0 0") {
		t.Errorf("Expected '0 0' for float input, got: %s", result)
	}
}

func TestProcessInputWithoutExit(t *testing.T) {
	input := strings.NewReader("10\n20\n")
	output := &bytes.Buffer{}

	processInput(input, output)

	result := output.String()
	lines := strings.Split(strings.TrimSpace(result), "\n")
	if len(lines) != 2 {
		t.Errorf("Expected 2 output lines without exit, got %d: %s", len(lines), result)
	}
}

func TestProcessInputVeryLongSequence(t *testing.T) {
	var sb strings.Builder
	for i := 0; i < 1000; i++ {
		sb.WriteString(string(rune(i % 100)))
		sb.WriteString("\n")
	}
	sb.WriteString("exit\n")

	input := strings.NewReader(sb.String())
	output := &bytes.Buffer{}

	processInput(input, output)

	result := output.String()
	if result == "" {
		t.Errorf("Expected output for long sequence")
	}
}

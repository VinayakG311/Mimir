package main

import (
	"bytes"
	"errors"
	"os/exec"
	"strings"
)

/*
Simple blacklist-based safety check.
This is intentionally basic, readable, and easy to extend.
*/
func isDangerousCommand(cmd string) bool {
	dangerous := []string{
		"rm ",
		"rm\t",
		"rm -",
		"mv /",
		"dd ",
		"shutdown",
		"reboot",
		":(){", // fork bomb
		"> /",
	}

	lower := strings.ToLower(cmd)

	for _, d := range dangerous {
		if strings.Contains(lower, d) {
			return true
		}
	}
	return false
}

/*
Executes a shell command safely.
Returns combined stdout + stderr.
*/
func runShellCommand(input string) (string, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "", nil
	}

	if isDangerousCommand(input) {
		return "", errors.New("blocked: dangerous command")
	}

	// Execute using system shell
	cmd := exec.Command("sh", "-c", input)
	out, err := cmd.CombinedOutput()

	if err != nil {
		return string(out), err
	}

	return string(out), nil
}

// Entry point for smart mode execution
func runSmartMode(userInput string) (string, error) {
	userInput = strings.TrimSpace(userInput)
	if userInput == "" {
		return "", nil
	}

	// Step 1: Call Python LLM script
	err := callLLM(userInput)
	if err != nil {
		return "", err
	}

	// Step 2: Execute generated bash script
	output, err := runGeneratedScript()
	if err != nil {
		return output, err
	}

	return output, nil
}

// Calls: python3 llm.py "<user statement>"
func callLLM(statement string) error {
	cmd := exec.Command(
		"python",
		"llm.py",
		statement,
	)

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		return errors.New(stderr.String())
	}

	return nil
}

// Executes the bash script created by llm.py
func runGeneratedScript() (string, error) {
	cmd := exec.Command("bash", "generated.sh")

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	output := stdout.String()

	if err != nil {
		return output, errors.New(stderr.String())
	}

	return output, nil
}

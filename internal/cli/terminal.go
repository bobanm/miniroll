package cli

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// term is the active terminal for the interactive CLI.
var term *terminal

type terminal struct {
	input    *bufio.Scanner
	output   io.Writer
	writeErr error
}

// choose displays numbered options and retries until it gets a valid one-based choice or an I/O error.
func (terminal *terminal) choose(options ...string) (int, error) {

	terminal.print("\n")
	for index, option := range options {
		terminal.print("[%d] %s\n", index+1, option)
	}
	terminal.print("\n")

	for {
		line, err := terminal.readLine("Choose > ")
		if err != nil {

			return 0, err
		}

		choice, err := strconv.Atoi(line)
		if err == nil && choice >= 1 && choice <= len(options) {

			return choice, nil
		}

		terminal.print("Choose a listed option.\n")
	}
}

// readLine prompts for input and trims surrounding whitespace.
func (terminal *terminal) readLine(prompt string) (string, error) {

	line, err := terminal.readRawLine(prompt)

	return strings.TrimSpace(line), err
}

// readRawLine prompts for input and preserves whitespace other than the line ending.
// It returns io.EOF when no input remains.
func (terminal *terminal) readRawLine(prompt string) (string, error) {

	if err := terminal.print("%s", prompt); err != nil {

		return "", err
	}

	if terminal.input.Scan() {
		err := terminal.print("\n")

		return terminal.input.Text(), err
	}

	if err := terminal.input.Err(); err != nil {

		return "", err
	}

	return "", io.EOF
}

// print returns the first write error and skips subsequent writes after a failure.
func (terminal *terminal) print(format string, args ...any) error {

	if terminal.writeErr == nil {
		_, terminal.writeErr = fmt.Fprintf(terminal.output, format, args...)
	}

	return terminal.writeErr
}

// printJSON writes one labeled, copyable JSON line between dividers.
func (terminal *terminal) printJSON(label string, value any) error {

	const jsonDivider = "- - - - - - - - - - - - - - - - - - - - - - - - - - - - - - -"

	encoded, err := json.Marshal(value)
	if err != nil {

		return err
	}

	return terminal.print("%s\n%s\n%s\n%s\n\n", label, jsonDivider, encoded, jsonDivider)
}

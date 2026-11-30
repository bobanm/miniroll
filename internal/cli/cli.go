// Package cli runs Miniroll's interactive game menu.
package cli

import (
	"bufio"
	"io"
)

// Run initializes the package's shared terminal with input and output and runs
// the main menu. It returns nil when the player exits or input ends. If I/O or
// gameplay fails, it returns the error.
func Run(input io.Reader, output io.Writer) error {

	term = &terminal{input: bufio.NewScanner(input), output: output}
	err := runMainMenu()
	if err == io.EOF {

		return nil
	}

	return err
}

// runMainMenu shows the game choices and dispatches the selected game.
func runMainMenu() error {

	for {
		choice, err := term.choose("🎲 Dice", "🎴 Red & Black", "🚪 Exit")
		if err != nil {

			return err
		}

		switch choice {
		case 1:
			if err := playDice(); err != nil {

				return err
			}
		case 2:
			if err := playRedBlack(); err != nil {

				return err
			}
		case 3:
			return nil
		}
	}
}

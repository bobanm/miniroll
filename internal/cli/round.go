package cli

import (
	"fmt"

	"miniroll/internal/decimal"
	"miniroll/internal/fairness"
	"miniroll/internal/game"
)

// readPlayerSeed hashes the player's exact input or generates a random seed for empty input.
func readPlayerSeed() (fairness.Seed, error) {

	line, err := term.readRawLine("Enter player seed text, or leave blank for a random seed > ")
	if err != nil {

		return fairness.Seed{}, err
	}
	if line == "" {

		return fairness.GenerateRandomSeed(), nil
	}

	return fairness.DeriveSeedFromText(line), nil
}

// readPositiveDecimal prompts for a positive scaled decimal.
func readPositiveDecimal(prompt string, scale int) (int64, error) {

	for {
		line, err := term.readLine(prompt)
		if err != nil {

			return 0, err
		}
		value, err := decimal.Parse(line, scale)
		if err != nil {
			term.print("Invalid number. %s.\n", err)

			continue
		}
		if value > 0 {

			return value, nil
		}
		term.print("Enter a positive number.\n")
	}
}

// printAndVerifyReceipt emits the JSON receipt and verifies it against the published commitment.
func printAndVerifyReceipt(receipt game.VerifiableReceipt, commitment fairness.RoundCommitment) error {

	if err := term.printJSON("\nRECEIPT", receipt); err != nil {

		return err
	}
	if err := game.WriteVerificationReport(term.output, receipt, &commitment); err != nil {

		return fmt.Errorf("automatic receipt verification failed: %w", err)
	}

	return nil
}

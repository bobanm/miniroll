package dice

import (
	"fmt"

	"miniroll/internal/decimal"
	"miniroll/internal/fairness"
)

// Receipt records a completed Dice round's proof, bet, and outcome.
type Receipt struct {
	Proof   fairness.Proof
	Bet     Bet
	Outcome Outcome
}

// Verify replays the draw and checks the roll, win status, and payout.
// An optional publishedCommitment argument is checked before replay. The returned checks list
// the successful comparisons in order, even when verification stops at a failure.
func (receipt Receipt) Verify(publishedCommitment *fairness.RoundCommitment) ([]string, error) {

	stream, checks, err := receipt.Proof.VerifyAndReplay(GameName, publishedCommitment)
	if err != nil {

		return checks, err
	}

	quote, err := NewQuote(receipt.Bet)
	if err != nil {

		return checks, fmt.Errorf("invalid bet: %w", err)
	}

	roll, err := sampleDice(stream)
	if err != nil {

		return checks, err
	}
	formattedRoll := decimal.Format(roll, Scale)
	if roll != receipt.Outcome.Roll {

		return checks, fmt.Errorf("roll mismatch: reconstructed %s, receipt claims %s",
			formattedRoll, decimal.Format(receipt.Outcome.Roll, Scale))
	}
	checks = append(checks, "Matched reconstructed roll · "+formattedRoll)

	outcome, err := quote.resolve(roll)
	if err != nil {

		return checks, err
	}

	if outcome.Won != receipt.Outcome.Won {

		return checks, fmt.Errorf("win status mismatch: calculated %t, receipt claims %t", outcome.Won, receipt.Outcome.Won)
	}
	checks = append(checks, fmt.Sprintf("Matched win status · %t", outcome.Won))

	if outcome.Payout != receipt.Outcome.Payout {

		return checks, fmt.Errorf("payout mismatch: calculated %s USDC, receipt claims %s USDC",
			decimal.FormatWithPrecision(outcome.Payout, decimal.USDCScale, decimal.USDCScale),
			decimal.FormatWithPrecision(receipt.Outcome.Payout, decimal.USDCScale, decimal.USDCScale))
	}

	return append(checks, "Matched payout · "+decimal.Format(outcome.Payout, decimal.USDCScale)+" USDC"), nil
}

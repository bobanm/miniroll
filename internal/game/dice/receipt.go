package dice

import (
	"errors"
	"fmt"
	"io"

	"miniroll/internal/decimal"
	"miniroll/internal/fairness"
)

// Receipt records a completed Dice round's proof, bet, and outcome.
type Receipt struct {
	Proof   fairness.Proof
	Bet     Bet
	Outcome Outcome
}

// verify replays the draw and checks the roll, win status, and payout.
// An optional publishedCommitment argument is checked before replay. The returned checks list
// the successful comparisons in order, even when verification stops at a failure.
func (receipt Receipt) verify(publishedCommitment *fairness.RoundCommitment) ([]string, error) {

	var checks []string

	if receipt.Proof.RoundCommitment.Game != gameName {

		return checks, fmt.Errorf("unsupported receipt game %q", receipt.Proof.RoundCommitment.Game)
	}

	if publishedCommitment != nil {
		if receipt.Proof.RoundCommitment != *publishedCommitment {

			return checks, errors.New("receipt does not match the original round commitment")
		}
		checks = append(checks, "Matched the original round commitment")
	}

	stream, serverSeedHash, err := receipt.Proof.Replay()
	if serverSeedHash != "" {
		checks = append(checks, "Matched server seed hash · "+serverSeedHash)
	}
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
	checks = append(checks, "Matched payout · "+decimal.Format(outcome.Payout, decimal.USDCScale)+" USDC")

	return checks, nil
}

// WriteVerification writes the successful Dice receipt checks in order and returns
// the first write error or the verification failure. On success it reports
// whether the published commitment was also checked.
func (receipt Receipt) WriteVerification(output io.Writer, publishedCommitment *fairness.RoundCommitment) error {

	checks, verificationErr := receipt.verify(publishedCommitment)
	for _, check := range checks {
		if _, err := fmt.Fprintf(output, "✅ %s\n", check); err != nil {

			return err
		}
	}
	if verificationErr != nil {

		return verificationErr
	}

	summary := "✅ Verified receipt consistency. Compare its round commitment with the one shown before the bet."
	if publishedCommitment != nil {
		summary = "✅ Receipt verified against the published round commitment"
	}
	_, err := fmt.Fprintln(output, summary)

	return err
}

package redblack

import (
	"fmt"

	"miniroll/internal/decimal"
	"miniroll/internal/fairness"
)

// Step records one guess and the card drawn in response.
type Step struct {
	Guess Color
	Card  Card
}

// IsWin reports whether the drawn card matches the guess.
func (step Step) IsWin() bool {

	return step.Card.Color() == step.Guess
}

// EndReason records whether play is ongoing or why the round ended.
type EndReason string

const (
	ongoing   EndReason = "ongoing"
	lost      EndReason = "loss"
	cashedOut EndReason = "cashOut"

	// ColorExhausted marks an automatic cash-out when only one color remains.
	ColorExhausted EndReason = "colorExhausted"
	// PayoutLimit marks an automatic cash-out when neither next payout fits.
	PayoutLimit EndReason = "payoutLimit"
)

// Outcome records all draws, the end reason, and the final payout in USDC subunits.
type Outcome struct {
	Steps     []Step
	EndReason EndReason
	Payout    int64
}

// Receipt records the proof, stake in USDC subunits, and outcome of a completed round.
type Receipt struct {
	Proof   fairness.Proof
	Stake   int64
	Outcome Outcome
}

// GetNetProfit returns the payout minus the stake in USDC subunits.
func (receipt Receipt) GetNetProfit() int64 {

	return receipt.Outcome.Payout - receipt.Stake
}

// Verify replays the shuffle and guesses and checks the closing action and payout.
// It returns the successful checks up to the first failure.
func (receipt Receipt) Verify(publishedCommitment *fairness.RoundCommitment) ([]string, error) {

	stream, checks, err := receipt.Proof.VerifyAndReplay(GameName, publishedCommitment)
	if err != nil {

		return checks, err
	}

	if len(receipt.Outcome.Steps) == 0 || len(receipt.Outcome.Steps) >= deckSize {

		return checks, fmt.Errorf("Red & Black receipt must contain between 1 and %d draws", deckSize-1)
	}

	round, err := prepareRound(stream, receipt.Stake, receipt.Proof)
	if err != nil {

		return checks, err
	}

	for index, claimedStep := range receipt.Outcome.Steps {
		step, _, err := round.Draw(claimedStep.Guess)
		if err != nil {

			return checks, fmt.Errorf("draw %d: %w", index+1, err)
		}
		if step.Card != claimedStep.Card {

			return checks, fmt.Errorf("draw %d mismatch: reconstructed %s, receipt claims %s", index+1, step.Card, claimedStep.Card)
		}
		checks = append(checks, fmt.Sprintf("Matched draw %d · guessed %s · drew %s", index+1, step.Guess, step.Card))
	}

	if receipt.Outcome.EndReason == cashedOut {
		if _, err := round.CashOut(); err != nil {

			return checks, fmt.Errorf("invalid cash out: %w", err)
		}
	}

	if round.outcome.EndReason == ongoing || round.outcome.EndReason != receipt.Outcome.EndReason {

		return checks, fmt.Errorf("round end mismatch: replayed %q, receipt claims %q", round.outcome.EndReason, receipt.Outcome.EndReason)
	}

	checks = append(checks, "Matched round end · "+string(round.outcome.EndReason))

	if round.outcome.Payout != receipt.Outcome.Payout {

		return checks, fmt.Errorf("payout mismatch: calculated %s USDC, receipt claims %s USDC",
			decimal.FormatWithPrecision(round.outcome.Payout, decimal.USDCScale, decimal.USDCScale),
			decimal.FormatWithPrecision(receipt.Outcome.Payout, decimal.USDCScale, decimal.USDCScale))
	}

	return append(checks, "Matched payout · "+decimal.Format(round.outcome.Payout, decimal.USDCScale)+" USDC"), nil
}

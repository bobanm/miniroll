package cli

import (
	"fmt"

	"miniroll/internal/decimal"
	"miniroll/internal/fairness"
	"miniroll/internal/game"
	"miniroll/internal/game/redblack"
)

const (
	redSquare   = "🟥"
	blackSquare = "⬛"
)

// playRedBlack collects the stake, offers playable guesses and cash out, and
// verifies the receipt when the round ends.
func playRedBlack() error {

	round := redblack.CreateRound()
	commitment := round.Commitment
	if err := term.printJSON("ROUND COMMITMENT", commitment); err != nil {

		return err
	}

	playerSeed, err := readPlayerSeed()
	if err != nil {

		return err
	}

	stakePrompt := fmt.Sprintf("Stake in USDC (minimum %s) > ", decimal.Format(game.MinimumStake, decimal.USDCScale))
	var stake int64
	for {
		stake, err = readPositiveDecimal(stakePrompt, decimal.USDCScale)
		if err != nil {

			return err
		}

		err = round.Start(playerSeed, stake)
		if err == nil {

			break
		}

		term.print("Invalid bet. %s.\n", err)
	}

	colorLabelEmojis := map[redblack.Color]string{redblack.Red: redSquare, redblack.Black: blackSquare}

	for stepCount := 1; ; stepCount++ {
		guesses := round.GetAvailableGuesses()
		var menuLabels []string
		for _, quote := range guesses {
			menuLabels = append(menuLabels, fmt.Sprintf("%s Guess %s · %.2f%% win chance (%d/%d) · %sx · Winning payout %s USDC · Profit on win %s USDC",
				colorLabelEmojis[quote.Color], quote.Color, 100*quote.GetWinProbability(), quote.MatchingCards, quote.RemainingCards, quote.Multiplier.FloatString(6),
				decimal.Format(quote.Payout, decimal.USDCScale), decimal.Format(quote.NetProfit, decimal.USDCScale)))
		}

		cashOutPayout, cashOutProfit, canCashOut := round.GetCashOutAmounts()
		if canCashOut {
			menuLabels = append(menuLabels, fmt.Sprintf("💰 Cash out · Payout %s USDC · Profit %s USDC",
				decimal.Format(cashOutPayout, decimal.USDCScale), decimal.Format(cashOutProfit, decimal.USDCScale)))
		} else {
			menuLabels = append(menuLabels, "❌ Cancel and return to menu")
		}

		choice, err := term.choose(menuLabels...)
		if err != nil {

			return err
		}
		// User selects cash out or cancel
		if choice == len(guesses)+1 {
			if !canCashOut {

				return nil
			}

			return cashOutRedBlack(round, commitment)
		}

		step, receipt, err := round.Draw(guesses[choice-1].Color)
		if err != nil {

			return err
		}

		cardColor := step.Card.Color()
		if step.IsWin() {
			term.print("🏆 Draw %d · %s %s · Win\n", stepCount, colorLabelEmojis[cardColor], step.Card)
		} else {
			term.print("😓 Draw %d · %s %s · Loss\n", stepCount, colorLabelEmojis[cardColor], step.Card)
		}

		if receipt != nil {

			return finishRedBlack(*receipt, commitment)
		}
	}
}

// cashOutRedBlack closes the round, prints its payout, and verifies its receipt.
func cashOutRedBlack(round *redblack.Round, commitment fairness.RoundCommitment) error {

	receipt, err := round.CashOut()
	if err != nil {

		return err
	}

	return finishRedBlack(receipt, commitment)
}

// finishRedBlack reports the actual payout and hands off to automatic receipt verification.
func finishRedBlack(receipt redblack.Receipt, commitment fairness.RoundCommitment) error {

	switch receipt.Outcome.EndReason {
	case redblack.ColorExhausted:
		term.print("Only one color remains. Cashed out automatically.\n")
	case redblack.PayoutLimit:
		term.print("Cashed out automatically because a win on either color would exceed the payout limit.\n")
	}
	term.print("Payout %s USDC · Net profit %s USDC\n",
		decimal.Format(receipt.Outcome.Payout, decimal.USDCScale), decimal.Format(receipt.GetNetProfit(), decimal.USDCScale))

	return printAndVerifyReceipt(receipt, commitment)
}

package cli

import (
	"fmt"

	"miniroll/internal/decimal"
	"miniroll/internal/game/dice"
	"miniroll/internal/fairness"
)

// playDice publishes the round commitment before collecting the bet and verifies
// the receipt against that commitment after a confirmed bet is resolved.
func playDice() error {

	round := dice.CreateRound()
	commitment := round.Commitment
	if err := term.printJSON("ROUND COMMITMENT", commitment); err != nil {

		return err
	}

	playerSeed, err := readPlayerSeed()
	if err != nil {

		return err
	}

	bet, quote, err := readDiceBet()
	if err != nil {

		return err
	}

	term.print("Stake %s USDC · %s %s\n",
		decimal.Format(bet.Stake, decimal.USDCScale),
		bet.Direction,
		decimal.Format(bet.Target, dice.Scale),
	)
	term.print("Win chance %s%% · Payout multiplier %sx\n",
		decimal.Format(quote.GetWinningOutcomes(), 2),
		quote.GetMultiplier().FloatString(6),
	)
	term.print("Winning payout %s USDC · Net profit on win %s USDC\n",
		decimal.Format(quote.GetWinningPayout(), decimal.USDCScale),
		decimal.Format(quote.GetWinningProfit(), decimal.USDCScale),
	)

	choice, err := term.choose("🎲 Place bet and roll", "❌ Cancel and return to menu")
	if err != nil || choice == 2 {

		return err
	}

	receipt, err := round.Roll(playerSeed, bet)
	if err != nil {

		return err
	}

	netAmount := receipt.Bet.CalculateNetProfit(receipt.Outcome.Payout)
	var badge, outcome, netLabel string

	if receipt.Outcome.Won {
		badge, outcome, netLabel = "🏆", "Win", "Net profit"
	} else {
		badge, outcome, netLabel = "😓", "Loss", "Net loss"
		netAmount = -netAmount
	}

	term.print("%s Roll %s · %s · Payout %s USDC · %s %s USDC\n",
		badge, decimal.Format(receipt.Outcome.Roll, dice.Scale), outcome,
		decimal.Format(receipt.Outcome.Payout, decimal.USDCScale),
		netLabel, decimal.Format(netAmount, decimal.USDCScale),
	)

	if err := term.printJSON("\nRECEIPT", receipt); err != nil {

		return err
	}

	if err := receipt.WriteVerification(term.output, &commitment); err != nil {

		return fmt.Errorf("automatic receipt verification failed: %w", err)
	}

	return nil
}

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

// readDiceBet collects a direction, target, and stake and retries if the bet cannot be quoted.
func readDiceBet() (dice.Bet, dice.Quote, error) {

	minimum := decimal.Format(dice.MinimumStake, decimal.USDCScale)
	stakePrompt := fmt.Sprintf("Stake in USDC (minimum %s) > ", minimum)

	for {
		choice, err := term.choose("🔻 Under", "🔺 Over")
		if err != nil {

			return dice.Bet{}, dice.Quote{}, err
		}

		direction := dice.Under
		if choice == 2 {
			direction = dice.Over
		}

		target, err := readPositiveDecimal("Target (0.01 ... 99.99) > ", dice.Scale)
		if err != nil {

			return dice.Bet{}, dice.Quote{}, err
		}

		stake, err := readPositiveDecimal(stakePrompt, decimal.USDCScale)
		if err != nil {

			return dice.Bet{}, dice.Quote{}, err
		}

		bet := dice.Bet{Direction: direction, Target: target, Stake: stake}
		quote, err := dice.NewQuote(bet)
		if err == nil {

			return bet, quote, nil
		}

		term.print("Invalid bet. %s.\n", err)
	}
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

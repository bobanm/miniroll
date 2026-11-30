package cli

import (
	"fmt"

	"miniroll/internal/decimal"
	"miniroll/internal/game"
	"miniroll/internal/game/dice"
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
	term.print("Win chance %.2f%% · Payout multiplier %sx\n",
		100*quote.GetWinProbability(),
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

	return printAndVerifyReceipt(receipt, commitment)
}

// readDiceBet collects a direction, target, and stake and retries if the bet cannot be quoted.
func readDiceBet() (dice.Bet, dice.Quote, error) {

	stakePrompt := fmt.Sprintf("Stake in USDC (minimum %s) > ", decimal.Format(game.MinimumStake, decimal.USDCScale))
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

package dice

import (
	"errors"
	"fmt"
	"math/big"

	"miniroll/internal/decimal"
	"miniroll/internal/game"
)

const (
	houseEdgeBP    = 100 // 1%.
	returnOutcomes = outcomeCount * (10_000 - houseEdgeBP) / 10_000
)

// Quote describes a validated bet and its terms before the roll is drawn.
type Quote struct {
	bet             Bet
	winningOutcomes int64
	winningPayout   int64
}

// NewQuote validates the bet and calculates the house-adjusted winning payout,
// rounded down to the smallest unit of USDC. It rejects bets with no winning
// outcomes and payouts below the stake or outside the supported range.
func NewQuote(bet Bet) (Quote, error) {

	if bet.Stake < game.MinimumStake {

		return Quote{}, fmt.Errorf("stake must be at least %s USDC", decimal.Format(game.MinimumStake, decimal.USDCScale))
	}
	if bet.Target < 0 || bet.Target >= outcomeCount {

		return Quote{}, errors.New("target must be between 0.00 and 99.99")
	}

	var winningOutcomes int64

	switch bet.Direction {
	case Under:
		winningOutcomes = bet.Target
	case Over:
		winningOutcomes = outcomeCount - bet.Target - 1
	default:

		return Quote{}, errors.New("direction must be Under or Over")
	}

	if winningOutcomes == 0 {

		return Quote{}, errors.New("no roll wins at that target and direction")
	}

	if winningOutcomes > returnOutcomes {

		return Quote{}, errors.New("the winning payout would be below the stake")
	}

	// Multiply exactly, then floor to the smallest unit of USDC. Use bigint because
	// the intermediate product may exceed int64 even when the payout fits.
	payout := big.NewInt(bet.Stake)
	payout.Mul(payout, big.NewInt(returnOutcomes))
	payout.Quo(payout, big.NewInt(winningOutcomes))

	if !payout.IsInt64() {

		return Quote{}, errors.New("the winning payout exceeds the supported amount")
	}

	return Quote{bet: bet, winningOutcomes: winningOutcomes, winningPayout: payout.Int64()}, nil
}

// GetWinProbability returns the win probability as a fraction for display.
func (quote Quote) GetWinProbability() float64 {

	return float64(quote.winningOutcomes) / outcomeCount
}

// GetWinningPayout returns the USDC paid on a win, including the stake.
func (quote Quote) GetWinningPayout() int64 {

	return quote.winningPayout
}

// GetWinningProfit returns the profit on a win after subtracting the stake.
func (quote Quote) GetWinningProfit() int64 {

	return quote.bet.CalculateNetProfit(quote.winningPayout)
}

// GetMultiplier returns the exact factor applied to the stake before rounding the payout.
func (quote Quote) GetMultiplier() *big.Rat {

	return big.NewRat(returnOutcomes, quote.winningOutcomes)
}

// resolve applies the quote to a roll in the Dice range. A tie or loss pays zero.
func (quote Quote) resolve(roll int64) (Outcome, error) {

	if roll < 0 || roll >= outcomeCount {

		return Outcome{}, errors.New("roll must be between 0.00 and 99.99")
	}

	won := (quote.bet.Direction == Under && roll < quote.bet.Target) ||
		(quote.bet.Direction == Over && roll > quote.bet.Target)
	outcome := Outcome{Roll: roll, Won: won}

	if won {
		outcome.Payout = quote.winningPayout
	}

	return outcome, nil
}

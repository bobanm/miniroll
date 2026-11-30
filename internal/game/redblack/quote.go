package redblack

import (
	"errors"
	"fmt"
	"math/big"
)

const (
	basisPointsPerUnit   = 10_000
	houseEdgeBasisPoints = 150 // 1.5%.
)

// Quote gives the odds, step multiplier, payout, and net profit after a win.
// Payout and NetProfit are in USDC subunits.
type Quote struct {
	Color          Color
	MatchingCards  int64
	RemainingCards int64
	Multiplier     *big.Rat
	Payout         int64
	NetProfit      int64
}

// newQuote computes the conditional odds and checks whether the payout fits in int64.
func newQuote(round *Round, guess Color) (Quote, error) {

	if round.value == nil {

		return Quote{}, errors.New("Red & Black round has not started")
	}
	if round.outcome.EndReason != ongoing {

		return Quote{}, errors.New("Red & Black round is already finished")
	}
	if guess != Red && guess != Black {

		return Quote{}, errors.New("guess must be red or black")
	}

	var matchingCards int64
	for _, card := range round.deck {
		if card.Color() == guess {
			matchingCards++
		}
	}
	if matchingCards == 0 {

		return Quote{}, fmt.Errorf("no %s cards remain", guess)
	}

	remainingCards := int64(len(round.deck))
	multiplier := big.NewRat((basisPointsPerUnit-houseEdgeBasisPoints)*remainingCards, basisPointsPerUnit*matchingCards)
	winningValue := new(big.Rat).Mul(round.value, multiplier)
	payout := new(big.Int).Quo(winningValue.Num(), winningValue.Denom())
	if !payout.IsInt64() {

		return Quote{}, errors.New("the winning payout exceeds the supported amount")
	}
	winningPayout := payout.Int64()

	return Quote{
		Color:          guess,
		MatchingCards:  matchingCards,
		RemainingCards: remainingCards,
		Multiplier:     multiplier,
		Payout:         winningPayout,
		NetProfit:      winningPayout - round.stake,
	}, nil
}

// GetWinProbability returns the chance of a correct guess as a fraction for display.
func (quote Quote) GetWinProbability() float64 {

	return float64(quote.MatchingCards) / float64(quote.RemainingCards)
}

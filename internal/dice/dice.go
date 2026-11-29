// Package dice implements Dice rules, rounds, and receipt verification.
package dice

const (
	gameName           = "dice"
	outcomeCount       = 10_000
	MinimumStake int64 = 1_000_000
)

// Scale is the number of decimal places stored in a Dice target or roll.
const Scale = 2

type Direction string

const (
	Under Direction = "under"
	Over  Direction = "over"
)

// Bet records a target in hundredths and a stake in USDC subunits.
type Bet struct {
	Direction Direction
	Target    int64
	Stake     int64
}

// Outcome records the roll in hundredths, the win status, and the payout in USDC subunits.
type Outcome struct {
	Roll   int64
	Won    bool
	Payout int64
}

// CalculateNetProfit subtracts the stake from the payout and returns a signed USDC amount.
func (bet Bet) CalculateNetProfit(payout int64) int64 {

	return payout - bet.Stake
}

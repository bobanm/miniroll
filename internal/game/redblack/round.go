package redblack

import (
	"errors"
	"fmt"
	"io"
	"math/big"
	"slices"

	"miniroll/internal/decimal"
	"miniroll/internal/fairness"
	"miniroll/internal/game"
)

// GameName identifies Red & Black receipts and separates their HMAC streams.
const GameName = "red-black"

// Round retains the server seed and the hidden deck until the round ends.
type Round struct {
	Commitment fairness.RoundCommitment
	serverSeed fairness.Seed
	proof      fairness.Proof
	stake      int64
	deck       []Card
	value      *big.Rat // Nil until the round starts.
	outcome    Outcome
}

// CreateRound generates a public commitment to the server seed before accepting input.
func CreateRound() *Round {

	commitment, serverSeed := fairness.CreateRoundCommitment(GameName)

	return &Round{Commitment: commitment, serverSeed: serverSeed}
}

// Start fixes the player seed and stake and shuffles the hidden deck.
func (round *Round) Start(playerSeed fairness.Seed, stake int64) error {

	if round.value != nil {

		return errors.New("Red & Black round has already started")
	}

	stream, _, err := round.Commitment.CreateRandomStream(round.serverSeed, playerSeed)
	if err != nil {

		return err
	}

	// Keep the proof private until the round ends.
	proof := round.Commitment.Reveal(round.serverSeed, playerSeed)
	started, err := prepareRound(stream, stake, proof)
	if err != nil {

		return err
	}

	*round = started

	return nil
}

// prepareRound validates the stake and initializes a round from its proof and stream.
func prepareRound(stream io.Reader, stake int64, proof fairness.Proof) (Round, error) {

	if stake < game.MinimumStake {
		minimum := decimal.Format(game.MinimumStake, decimal.USDCScale)

		return Round{}, fmt.Errorf("stake must be at least %s USDC", minimum)
	}

	deck, err := shuffleDeck(stream)
	if err != nil {

		return Round{}, err
	}
	round := Round{
		Commitment: proof.RoundCommitment,
		proof:      proof,
		stake:      stake,
		deck:       deck,
		value:      big.NewRat(stake, 1),
		outcome:    Outcome{EndReason: ongoing},
	}

	// Check if the payout after the first step would overflow.
	// Both colors have the same opening odds, so one quote is enough.
	if _, err := newQuote(&round, Red); err != nil {

		return Round{}, err
	}

	return round, nil
}

// GetAvailableGuesses reports playable quotes in red, then black order. It
// returns no guesses before the round starts or after it ends.
func (round *Round) GetAvailableGuesses() []Quote {

	if round.outcome.EndReason != ongoing {

		return nil
	}

	var guesses []Quote
	for _, color := range [...]Color{Red, Black} {
		quote, err := newQuote(round, color)
		if err == nil {
			guesses = append(guesses, quote)
		}
	}

	return guesses
}

// GetCashOutAmounts reports the payout and net profit in USDC subunits when
// manual cash-out is available.
func (round *Round) GetCashOutAmounts() (payout, netProfit int64, available bool) {

	if round.validateCashOut() != nil {

		return 0, 0, false
	}

	payout = round.outcome.Payout

	return payout, payout - round.stake, true
}

// Draw resolves one guess. It returns a receipt only when that draw ends the round.
func (round *Round) Draw(guess Color) (Step, *Receipt, error) {

	quote, err := newQuote(round, guess)
	if err != nil {

		return Step{}, nil, err
	}

	// Remove the top card from the deck
	step := Step{Guess: guess, Card: round.deck[0]}
	round.deck = round.deck[1:]
	round.outcome.Steps = append(round.outcome.Steps, step)

	if !step.IsWin() {
		round.outcome.EndReason = lost
		round.outcome.Payout = 0
	} else {
		round.value.Mul(round.value, quote.Multiplier)
		round.outcome.Payout = quote.Payout
		// A winning draw can only exhaust the guessed color.
		guessedColorCardsRemaining := slices.ContainsFunc(round.deck, func(card Card) bool {
			return card.Color() == guess
		})

		if !guessedColorCardsRemaining {
			round.outcome.EndReason = ColorExhausted
		} else if len(round.GetAvailableGuesses()) == 0 {
			// Both colors remain, so the payout limit is what rules out both guesses.
			round.outcome.EndReason = PayoutLimit
		}
	}

	if round.outcome.EndReason == ongoing {

		return step, nil, nil
	}

	receipt := round.makeReceipt()

	return step, &receipt, nil
}

// validateCashOut rejects cash-out before a win or after the round ends.
func (round *Round) validateCashOut() error {

	if round.value == nil {

		return errors.New("Red & Black round has not started")
	}
	if round.outcome.EndReason != ongoing {

		return errors.New("Red & Black round is already finished")
	}
	if len(round.outcome.Steps) == 0 {

		return errors.New("cash out requires a winning draw")
	}

	return nil
}

// CashOut ends an open round after a winning draw and reveals its receipt.
func (round *Round) CashOut() (Receipt, error) {

	if err := round.validateCashOut(); err != nil {

		return Receipt{}, err
	}

	round.outcome.EndReason = cashedOut

	return round.makeReceipt(), nil
}

// makeReceipt reveals the seeds and completed outcome for replay.
func (round *Round) makeReceipt() Receipt {

	return Receipt{
		Proof:   round.proof,
		Stake:   round.stake,
		Outcome: round.outcome,
	}
}

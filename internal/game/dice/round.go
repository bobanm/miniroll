package dice

import (
	"errors"
	"fmt"
	"io"

	"miniroll/internal/fairness"
)

// Round owns the unrevealed server seed for a single in-memory Dice round.
type Round struct {
	// Commitment is the public round commitment shown before the player places a bet.
	Commitment fairness.RoundCommitment
	serverSeed fairness.Seed
	finished   bool
}

// CreateRound generates a Dice round commitment and retains its private server seed.
func CreateRound() *Round {

	commitment, seed := fairness.CreateRoundCommitment(gameName)

	return &Round{Commitment: commitment, serverSeed: seed}
}

// Roll validates the bet and resolves a Dice roll. Only a successful roll reveals
// the seed and closes the round.
func (round *Round) Roll(playerSeed fairness.Seed, bet Bet) (Receipt, error) {

	if round.finished {

		return Receipt{}, errors.New("Dice round is already finished")
	}

	quote, err := NewQuote(bet)
	if err != nil {

		return Receipt{}, err
	}

	stream, _, err := round.Commitment.CreateRandomStream(round.serverSeed, playerSeed)
	if err != nil {

		return Receipt{}, err
	}

	roll, err := sampleDice(stream)
	if err != nil {

		return Receipt{}, err
	}

	outcome, err := quote.resolve(roll)
	if err != nil {

		return Receipt{}, err
	}

	round.finished = true

	return Receipt{
		Proof:   round.Commitment.Reveal(round.serverSeed, playerSeed),
		Bet:     bet,
		Outcome: outcome,
	}, nil
}

// sampleDice draws uniformly from the 10,000 Dice outcomes in integer hundredths.
func sampleDice(source io.Reader) (int64, error) {

	roll, err := fairness.SampleUniform(source, outcomeCount)
	if err != nil {

		return 0, fmt.Errorf("sample Dice outcome: %w", err)
	}

	return int64(roll), nil
}

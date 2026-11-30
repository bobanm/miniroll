package fairness

import (
	"errors"
	"fmt"
	"io"
)

// Proof contains the revealed inputs needed to replay a finished round's draws.
type Proof struct {
	RoundCommitment RoundCommitment
	PlayerSeed      string
	ServerSeed      string
}

// VerifyAndReplay checks the game ID and optional published commitment before replay.
// It returns the stream and the successful comparisons up to the first failure.
func (proof Proof) VerifyAndReplay(gameID string, publishedCommitment *RoundCommitment) (io.Reader, []string, error) {

	var checks []string

	if proof.RoundCommitment.GameID != gameID {

		return nil, checks, fmt.Errorf("unsupported receipt game %q", proof.RoundCommitment.GameID)
	}

	if publishedCommitment != nil {
		if proof.RoundCommitment != *publishedCommitment {

			return nil, checks, errors.New("receipt does not match the original round commitment")
		}
		checks = append(checks, "Matched the original round commitment")
	}

	stream, serverSeedHash, err := proof.replay()
	if serverSeedHash != "" {
		checks = append(checks, "Matched server seed hash · "+serverSeedHash)
	}

	return stream, checks, err
}

// replay reconstructs the stream from the proof's revealed seeds and round commitment.
// It returns the stream and the matched server seed hash on success. If the
// round context is invalid after the hash matches, it returns the hash with the error.
func (proof Proof) replay() (io.Reader, string, error) {

	serverSeed, err := parseHexSeed(proof.ServerSeed)
	if err != nil {

		return nil, "", fmt.Errorf("invalid server seed: %w", err)
	}

	playerSeed, err := parseHexSeed(proof.PlayerSeed)
	if err != nil {

		return nil, "", fmt.Errorf("invalid player seed: %w", err)
	}

	return proof.RoundCommitment.CreateRandomStream(serverSeed, playerSeed)
}

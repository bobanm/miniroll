// Package fairness implements seed commitments and replayable randomness for game rounds.
package fairness

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
)

const roundIDSize = 16

// RoundCommitment contains the round identifiers and server seed hash shown before betting.
type RoundCommitment struct {
	GameID         string
	RoundID        string
	ServerSeedHash string
}

// CreateRoundCommitment returns the public round commitment and the private server seed.
func CreateRoundCommitment(gameID string) (RoundCommitment, Seed) {

	var roundID [roundIDSize]byte
	rand.Read(roundID[:])
	seed := GenerateRandomSeed()

	return RoundCommitment{
		GameID:         gameID,
		RoundID:        hex.EncodeToString(roundID[:]),
		ServerSeedHash: calculateServerSeedHash(seed),
	}, seed
}

// CreateRandomStream verifies the server seed and initializes a deterministic HMAC stream.
// It returns the stream and the matched server seed hash. If the hash matches
// but the round context is invalid, it returns the hash with the error.
func (commitment RoundCommitment) CreateRandomStream(serverSeed, playerSeed Seed) (io.Reader, string, error) {

	serverSeedHash := calculateServerSeedHash(serverSeed)
	if serverSeedHash != commitment.ServerSeedHash {

		return nil, "", fmt.Errorf("server seed hash mismatch: derived %s, round commitment claims %q", serverSeedHash, commitment.ServerSeedHash)
	}

	message, err := commitment.encodeStreamMessage(playerSeed)
	if err != nil {

		return nil, serverSeedHash, err
	}

	return &digestStream{seed: serverSeed, message: message, offset: sha256.Size}, serverSeedHash, nil
}

// encodeStreamMessage validates the game ID and round ID and encodes the HMAC input.
func (commitment RoundCommitment) encodeStreamMessage(playerSeed Seed) ([]byte, error) {

	if commitment.GameID == "" || len(commitment.RoundID) != hex.EncodedLen(roundIDSize) {

		return nil, errors.New("invalid round context")
	}
	var roundID [roundIDSize]byte
	if _, err := hex.Decode(roundID[:], []byte(commitment.RoundID)); err != nil {

		return nil, errors.New("invalid round ID")
	}

	// The round ID, player seed and counter have fixed widths, so the game
	// ID has an unambiguous boundary without a delimiter.
	message := make([]byte, 0, len(commitment.GameID)+len(roundID)+len(playerSeed)+8)
	message = append(message, commitment.GameID...)
	message = append(message, roundID[:]...)
	message = append(message, playerSeed[:]...)

	// Reserve the last eight bytes for the digest counter, starting at zero.
	message = binary.BigEndian.AppendUint64(message, 0)

	return message, nil
}

// Reveal combines the round commitment and both seeds into a proof for a finished round.
func (commitment RoundCommitment) Reveal(serverSeed, playerSeed Seed) Proof {

	return Proof{
		RoundCommitment: commitment,
		PlayerSeed:      playerSeed.encodeToHex(),
		ServerSeed:      serverSeed.encodeToHex(),
	}
}

// calculateServerSeedHash returns the lowercase hexadecimal SHA-256 digest of the raw seed bytes.
func calculateServerSeedHash(seed Seed) string {

	digest := sha256.Sum256(seed[:])

	return hex.EncodeToString(digest[:])
}

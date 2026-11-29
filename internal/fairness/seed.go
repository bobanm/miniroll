package fairness

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
)

// Seed is a 32-byte server or player contribution to a round's randomness.
type Seed [32]byte

// GenerateRandomSeed draws a 32-byte seed from the system's cryptographic random source.
func GenerateRandomSeed() Seed {

	var seed Seed
	rand.Read(seed[:])

	return seed
}

// DeriveSeedFromText hashes the exact text bytes into a 32-byte seed.
func DeriveSeedFromText(input string) Seed {

	return sha256.Sum256([]byte(input))
}

// parseHexSeed decodes 64 hexadecimal characters into a 32-byte seed.
// It returns an error if the input has the wrong length or contains non-hexadecimal characters.
func parseHexSeed(hexSeed string) (Seed, error) {

	var seed Seed
	expectedLength := hex.EncodedLen(len(seed))
	if len(hexSeed) != expectedLength {

		return Seed{}, fmt.Errorf("seed must contain exactly %d hexadecimal characters (got %d bytes)", expectedLength, len(hexSeed))
	}

	if _, err := hex.Decode(seed[:], []byte(hexSeed)); err != nil {

		return Seed{}, errors.New("seed contains a non-hexadecimal character")
	}

	return seed, nil
}

// encodeToHex returns the seed as 64 lowercase hexadecimal characters.
func (seed Seed) encodeToHex() string {

	return hex.EncodeToString(seed[:])
}

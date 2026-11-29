package fairness

import (
	"encoding/binary"
	"errors"
	"io"
	"math"
	"math/bits"
)

// SampleUniform returns a uniform integer in [0, bound) from a uniform byte stream.
// It reads the fewest big-endian bytes needed to represent bound - 1, up to eight.
// It rejects candidates in the incomplete final group to avoid modulo bias.
// A bound of zero returns an error. A bound of one returns zero without reading.
func SampleUniform(source io.Reader, bound uint64) (uint64, error) {

	if bound == 0 {

		return 0, errors.New("sampling bound must be at least one")
	}

	if bound == 1 {

		return 0, nil
	}

	// Calculate how many bytes is needed to store a number of up to bound - 1
	// e.g. for Dice: 16 + 7 / 8 = 2
	width := (bits.Len64(bound-1) + 7) / 8
	// The biggest unsigned number that can be stored in width number of bytes
	maxCandidate := uint64(math.MaxUint64) >> (64 - 8*width)
	// Compute (maxCandidate + 1) % bound without overflowing at eight bytes
	// e.g. for Dice: (65_535 % 10_000 + 1) % 10_000 = 5_536
	rejectedCount := (maxCandidate%bound + 1) % bound
	// The biggest number which does not introduce modulo bias
	// e.g. for Dice: 65_535 - 5_536 = 59_999
	lastAccepted := maxCandidate - rejectedCount

	var candidateBytes [8]byte

	for {
		// Slice over candidateBytes array ensures that io.ReadFull reads only the required number of bytes
		if _, err := io.ReadFull(source, candidateBytes[len(candidateBytes)-width:]); err != nil {

			return 0, err
		}
		candidate := binary.BigEndian.Uint64(candidateBytes[:])

		if candidate <= lastAccepted {

			return candidate % bound, nil
		}
	}
}

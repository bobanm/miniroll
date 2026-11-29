package fairness

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"io"
	"math"
)

// Reads successive HMAC digests without losing unused bytes.
type digestStream struct {
	seed      Seed
	message   []byte
	digest    [sha256.Size]byte
	offset    int
	counter   uint64
	exhausted bool
}

// Read fills destination from successive digests, preserving unused bytes for the next call.
// It returns a short count with io.EOF if the counter space runs out.
func (stream *digestStream) Read(destination []byte) (int, error) {

	written := 0
	for written < len(destination) {
		if stream.offset == len(stream.digest) {
			if stream.exhausted {

				return written, io.EOF
			}
			// Generate new digest, if the existing one is used up
			stream.generateDigest()
		}

		// Copy only the necessary bytes from digest to destination
		copied := copy(destination[written:], stream.digest[stream.offset:])
		written += copied
		stream.offset += copied
	}

	return written, nil
}

// generateDigest computes the HMAC for the current counter and resets the read offset.
// It marks the last digest as final to prevent counter wraparound.
func (stream *digestStream) generateDigest() {

	binary.BigEndian.PutUint64(stream.message[len(stream.message)-8:], stream.counter)
	mac := hmac.New(sha256.New, stream.seed[:])
	mac.Write(stream.message)
	copy(stream.digest[:], mac.Sum(nil))
	stream.offset = 0

	if stream.counter == math.MaxUint64 {
		stream.exhausted = true

		return
	}

	stream.counter++
}

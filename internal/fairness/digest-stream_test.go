package fairness

import (
	"io"
	"math"
	"testing"
)

func TestStopsBeforeCounterWraps(t *testing.T) {

	commitment, seed := CreateRoundCommitment("dice")
	source, _, err := commitment.CreateRandomStream(seed, Seed{})
	if err != nil {

		t.Fatal(err)
	}
	source.(*digestStream).counter = math.MaxUint64
	if _, err := io.ReadFull(source, make([]byte, 32)); err != nil {

		t.Fatal(err)
	}
	if _, err := io.ReadFull(source, make([]byte, 1)); err != io.EOF {

		t.Fatalf("got %v after the last digest, want EOF", err)
	}
}

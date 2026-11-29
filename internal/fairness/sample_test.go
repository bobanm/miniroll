package fairness

import (
	"bytes"
	"io"
	"math"
	"testing"
)

func TestSamplesAtRejectionAndWidthBoundaries(t *testing.T) {

	tests := []struct {
		name  string
		bound uint64
		data  []byte
		want  uint64
	}{
		{"samples Dice", 10_000, []byte{0xea, 0x60, 0xff, 0xff, 0xea, 0x5f}, 99_99},
		{"samples the first shuffle index", 52, []byte{208, 255, 207}, 51},
		{"shrinks the shuffle bound", 51, []byte{255, 254}, 50},
		{"samples above the two-byte range", 1<<16 + 1, []byte{1, 0, 0}, 1 << 16},
		{
			"accepts the largest candidate at an eight-byte power-of-two bound",
			1 << 63,
			[]byte{255, 255, 255, 255, 255, 255, 255, 255},
			1<<63 - 1,
		},
		{
			"rejects the eight-byte tail at a non-power-of-two bound",
			1<<63 + 1,
			[]byte{128, 0, 0, 0, 0, 0, 0, 1, 128, 0, 0, 0, 0, 0, 0, 0},
			1 << 63,
		},
		{
			"rejects only the largest candidate at the maximum bound",
			math.MaxUint64,
			[]byte{255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 254},
			math.MaxUint64 - 1,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			reader := bytes.NewReader(test.data)
			got, err := SampleUniform(reader, test.bound)
			if err != nil || got != test.want || reader.Len() != 0 {

				t.Fatalf("got %d, %v and %d unread bytes, want %d and no unread bytes", got, err, reader.Len(), test.want)
			}
		})
	}
}

func TestSamplesLargestCandidateAtWholeByteBounds(t *testing.T) {

	for width := 1; width < 8; width++ {
		bound := uint64(1) << (8 * width)
		reader := bytes.NewReader(bytes.Repeat([]byte{255}, width))
		got, err := SampleUniform(reader, bound)
		if err != nil || got != bound-1 || reader.Len() != 0 {

			t.Errorf("bound %d produced %d, %v and %d unread bytes, want %d and no unread bytes",
				bound, got, err, reader.Len(), bound-1)
		}
	}
}

func TestSamplesEachAcceptedCandidateEqually(t *testing.T) {

	for _, bound := range []uint64{52, 51, 10_000} {
		counts := make([]uint64, bound)
		sourceSize := uint64(256)
		if bound > sourceSize {
			sourceSize = 65_536
		}
		for candidate := uint64(0); candidate < sourceSize; candidate++ {
			input := []byte{byte(candidate)}
			if sourceSize == 65_536 {
				input = []byte{byte(candidate >> 8), byte(candidate)}
			}
			outcome, err := SampleUniform(bytes.NewReader(input), bound)
			if candidate >= sourceSize-sourceSize%bound {
				if err != io.EOF {

					t.Fatalf("bound %d accepted rejected candidate %d", bound, candidate)
				}

				continue
			}
			if err != nil || outcome >= bound {

				t.Fatalf("bound %d, candidate %d produced %d, %v", bound, candidate, outcome, err)
			}
			counts[outcome]++
		}
		for outcome, count := range counts {
			if count != sourceSize/bound {

				t.Fatalf("bound %d assigns %d candidates to outcome %d", bound, count, outcome)
			}
		}
	}
}

func TestRejectsInvalidBoundsAndIncompleteInput(t *testing.T) {

	if _, err := SampleUniform(bytes.NewReader(nil), 0); err == nil {

		t.Fatal("accepted zero bound")
	}
	if got, err := SampleUniform(bytes.NewReader(nil), 1); got != 0 || err != nil {

		t.Fatalf("sampling one choice returned %d, %v", got, err)
	}
	if _, err := SampleUniform(bytes.NewReader([]byte{12}), 10_000); err != io.ErrUnexpectedEOF {

		t.Fatalf("got %v, want unexpected EOF", err)
	}
}

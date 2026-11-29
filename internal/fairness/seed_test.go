package fairness

import "testing"

func TestDerivesPlayerSeedFromExactText(t *testing.T) {

	const expectedSeed = "43980958cd40671e061a995b42f1862a9484dcecabcde97fa082d8631e70a8b9"
	seed := DeriveSeedFromText("  café 🙂  ")
	if got := seed.encodeToHex(); got != expectedSeed {

		t.Fatalf("derived seed %s, want %s", got, expectedSeed)
	}
}

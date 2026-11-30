package fairness

import (
	"encoding/hex"
	"io"
	"strings"
	"testing"
)

func TestReplaysHMACAcrossDigests(t *testing.T) {

	proof := getReferenceProof()
	stream, serverSeedHash, err := proof.replay()
	if err != nil {

		t.Fatal(err)
	}
	if serverSeedHash != proof.RoundCommitment.ServerSeedHash {

		t.Fatalf("matched server seed hash %q, want %q", serverSeedHash, proof.RoundCommitment.ServerSeedHash)
	}
	const expectedDigests = "1b93699473acbabb87ceef990eafd056e5f149e5307d9c2e537730b1af281292d9ec5f98ddadc14ffd49212cdc1cc1ccb9b99e82daa18f1f6e74efc421198d66"
	got := make([]byte, 64)
	for _, part := range [][]byte{got[:31], got[31:34], got[34:]} {
		if _, err := io.ReadFull(stream, part); err != nil {

			t.Fatal(err)
		}
	}
	if hex.EncodeToString(got) != expectedDigests {

		t.Fatalf("got %x, want %s", got, expectedDigests)
	}
}

func TestRejectsInvalidProof(t *testing.T) {

	proof := getReferenceProof()
	tests := map[string]func(*Proof){
		"changes the server seed hash": func(p *Proof) { p.RoundCommitment.ServerSeedHash = p.ServerSeed },
		"reveals another seed":         func(p *Proof) { p.ServerSeed = p.PlayerSeed },
		"uses a short seed":            func(p *Proof) { p.PlayerSeed = "ab" },
		"uses non-hex digits":          func(p *Proof) { p.ServerSeed = strings.Repeat("g", 64) },
	}
	for name, change := range tests {
		t.Run(name, func(t *testing.T) {
			changed := proof
			change(&changed)
			if _, _, err := changed.replay(); err == nil {

				t.Fatal("accepted an invalid proof")
			}
		})
	}
}

func TestRejectsMalformedRoundContext(t *testing.T) {

	proof := getReferenceProof()
	for _, change := range []func(*RoundCommitment){
		func(commitment *RoundCommitment) { commitment.GameID = "" },
		func(commitment *RoundCommitment) { commitment.RoundID = "ab" },
		func(commitment *RoundCommitment) { commitment.RoundID = strings.Repeat("g", 32) },
	} {
		changed := proof
		change(&changed.RoundCommitment)
		_, serverSeedHash, err := changed.replay()
		if err == nil {

			t.Fatalf("accepted malformed round commitment %+v", changed.RoundCommitment)
		}
		if serverSeedHash != proof.RoundCommitment.ServerSeedHash {

			t.Fatalf("matched server seed hash %q before rejecting the context, want %q", serverSeedHash, proof.RoundCommitment.ServerSeedHash)
		}
	}
}

func getReferenceProof() Proof {

	return Proof{
		RoundCommitment: RoundCommitment{
			GameID:         "dice",
			RoundID:        "1445fdf508499c7aa44964a1686c8da3",
			ServerSeedHash: "49de050c406211ab2ee30b9036099bf3983cbbf51b175185323e87ec89247c80",
		},
		PlayerSeed: "7b408b7cbdbbfbc2f898dbabec6ac7355f3827459dc53501fb699b42b95ce36a",
		ServerSeed: "f6fbe7001a0f26f75c446ddc77a13d24b0d970225ce11b3c167ee696a8593358",
	}
}

package dice

import (
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"

	"miniroll/internal/fairness"
)

func TestRollsOnceAndPublishesVerifiableReceipt(t *testing.T) {

	round := CreateRound()
	commitment := round.Commitment
	playerSeed := fairness.GenerateRandomSeed()
	bet := Bet{Direction: Under, Target: 50_00, Stake: 1_000_000}

	if _, err := round.Roll(playerSeed, Bet{}); err == nil {

		t.Fatal("accepted an invalid bet")
	}
	if round.Commitment != commitment {

		t.Fatal("invalid bet changed the round commitment")
	}
	receipt, err := round.Roll(playerSeed, bet)
	if err != nil {

		t.Fatal(err)
	}
	expectedPlayerSeed := hex.EncodeToString(playerSeed[:])
	if receipt.Proof.RoundCommitment != commitment || receipt.Bet != bet || receipt.Proof.PlayerSeed != expectedPlayerSeed {

		t.Fatalf("receipt did not preserve the inputs: %+v", receipt)
	}
	if _, err := receipt.Verify(&commitment); err != nil {

		t.Fatalf("could not verify receipt: %v", err)
	}
	if _, err := round.Roll(playerSeed, bet); err == nil {

		t.Fatal("accepted a second bet with the revealed server seed")
	}
}

func TestRejectsTamperedReceipt(t *testing.T) {

	round := CreateRound()
	commitment := round.Commitment
	receipt, err := round.Roll(fairness.GenerateRandomSeed(), Bet{Direction: Under, Target: 50_00, Stake: 1_000_000})
	if err != nil {

		t.Fatal(err)
	}
	tests := map[string]func(*Receipt){
		"changes the seed":          func(r *Receipt) { r.Proof.ServerSeed = r.Proof.PlayerSeed },
		"changes the roll":          func(r *Receipt) { r.Outcome.Roll = (r.Outcome.Roll + 1) % outcomeCount },
		"uses a negative roll":      func(r *Receipt) { r.Outcome.Roll = -1 },
		"uses an out-of-range roll": func(r *Receipt) { r.Outcome.Roll = outcomeCount },
		"changes win status":        func(r *Receipt) { r.Outcome.Won = !r.Outcome.Won },
		"changes the payout":        func(r *Receipt) { r.Outcome.Payout++ },
		"uses a negative payout":    func(r *Receipt) { r.Outcome.Payout = -1 },
		"changes the game ID":       func(r *Receipt) { r.Proof.RoundCommitment.GameID = "red-or-black" },
		"uses a negative target":    func(r *Receipt) { r.Bet.Target = -1 },
		"uses an invalid bet":       func(r *Receipt) { r.Bet.Stake = 0 },
	}
	for name, change := range tests {
		t.Run(name, func(t *testing.T) {
			changed := receipt
			change(&changed)
			if _, err := changed.Verify(&commitment); err == nil {

				t.Fatal("verified a tampered receipt")
			}
		})
	}
}

func TestReplaysThePublishedDiceVector(t *testing.T) {

	const receiptJSON = `{
		"Proof": {
			"RoundCommitment": {
				"GameID": "dice",
				"RoundID": "1445fdf508499c7aa44964a1686c8da3",
				"ServerSeedHash": "49de050c406211ab2ee30b9036099bf3983cbbf51b175185323e87ec89247c80"
			},
			"PlayerSeed": "7b408b7cbdbbfbc2f898dbabec6ac7355f3827459dc53501fb699b42b95ce36a",
			"ServerSeed": "f6fbe7001a0f26f75c446ddc77a13d24b0d970225ce11b3c167ee696a8593358"
		},
		"Bet": {"Direction": "over", "Target": 4999, "Stake": 100250001},
		"Outcome": {"Roll": 7059, "Won": true, "Payout": 198495001}
	}`
	var receipt Receipt
	if err := json.Unmarshal([]byte(receiptJSON), &receipt); err != nil {

		t.Fatal(err)
	}

	encoded, err := json.Marshal(receipt)
	if err != nil {

		t.Fatal(err)
	}
	var values struct {
		Bet     struct{ Target, Stake int64 }
		Outcome struct{ Roll, Payout int64 }
	}
	if err := json.Unmarshal(encoded, &values); err != nil {

		t.Fatalf("expected integer values in the encoded receipt: %v", err)
	}
	if values.Bet.Target != 49_99 || values.Outcome.Roll != 70_59 ||
		values.Bet.Stake != 100_250_001 || values.Outcome.Payout != 198_495_001 {

		t.Fatalf("encoded unexpected receipt values: %+v", values)
	}

	commitment := receipt.Proof.RoundCommitment
	for _, test := range []struct {
		publishedCommitment *fairness.RoundCommitment
		checksPassed        int
	}{{&commitment, 5}, {nil, 4}} {
		checks, err := receipt.Verify(test.publishedCommitment)
		if err != nil {

			t.Fatalf("could not verify the published Dice vector: %v", err)
		}
		if len(checks) != test.checksPassed {

			t.Fatalf("recorded %d successful checks, want %d", len(checks), test.checksPassed)
		}
	}

	otherCommitment := commitment
	otherCommitment.RoundID = "2445fdf508499c7aa44964a1686c8da3"
	tests := []struct {
		name                string
		change              func(*Receipt)
		publishedCommitment *fairness.RoundCommitment
		reason              string
		checksPassed        int
	}{
		{"stops at the original round commitment", func(*Receipt) {}, &otherCommitment, "original round commitment", 0},
		{
			"stops at an invalid server seed length",
			func(r *Receipt) { r.Proof.ServerSeed = "ab" },
			nil,
			"invalid server seed: seed must contain exactly 64 hexadecimal characters (got 2 bytes)",
			0,
		},
		{
			"stops at a non-hexadecimal player seed",
			func(r *Receipt) { r.Proof.PlayerSeed = strings.Repeat("g", 64) },
			nil,
			"invalid player seed: seed contains a non-hexadecimal character",
			0,
		},
		{"stops at the server seed hash", func(r *Receipt) { r.Proof.ServerSeed = r.Proof.PlayerSeed }, nil, "server seed hash mismatch", 0},
		{"stops at an invalid round ID", func(r *Receipt) { r.Proof.RoundCommitment.RoundID = strings.Repeat("g", 32) }, nil, "invalid round ID", 1},
		{"stops at a stake below the minimum", func(r *Receipt) { r.Bet.Stake = 999_999 }, nil, "stake must be at least 1.00 USDC", 1},
		{"stops at the roll before checking the payout", func(r *Receipt) {
			r.Outcome.Roll--
			r.Outcome.Payout++
		}, nil, "roll mismatch", 1},
		{"stops at win status", func(r *Receipt) { r.Outcome.Won = false }, nil, "win status mismatch", 2},
		{"stops at the payout", func(r *Receipt) { r.Outcome.Payout++ }, nil, "payout mismatch", 3},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			changed := receipt
			test.change(&changed)
			checks, err := changed.Verify(test.publishedCommitment)
			if err == nil || !strings.Contains(err.Error(), test.reason) {

				t.Fatalf("got error %v, want %q", err, test.reason)
			}
			if len(checks) != test.checksPassed {

				t.Fatalf("recorded %d successful checks before failure, want %d", len(checks), test.checksPassed)
			}
		})
	}
}

func TestRejectsReceiptForAnotherGame(t *testing.T) {

	commitment, serverSeed := fairness.CreateRoundCommitment("red-or-black")
	proof := commitment.Reveal(serverSeed, fairness.GenerateRandomSeed())
	receipt := Receipt{Proof: proof}
	if _, err := receipt.Verify(nil); err == nil {

		t.Fatal("replayed another game's proof as Dice")
	}
}

func TestEncodesZeroValuedReceiptOutcomeFields(t *testing.T) {

	encoded, err := json.Marshal(Receipt{})
	if err != nil {

		t.Fatal(err)
	}

	var fields struct {
		Outcome map[string]json.RawMessage
	}
	if err := json.Unmarshal(encoded, &fields); err != nil {

		t.Fatal(err)
	}

	for name, want := range map[string]string{"Roll": "0", "Won": "false", "Payout": "0"} {
		if got := string(fields.Outcome[name]); got != want {

			t.Errorf("encoded Outcome.%s as %q, want %q", name, got, want)
		}
	}
}

func TestRejectsFractionalReceiptNumbers(t *testing.T) {

	for _, input := range []string{
		`{"Bet":{"Target":50,"Stake":1.25},"Outcome":{"Roll":0,"Won":false,"Payout":0}}`,
		`{"Bet":{"Target":50,"Stake":1000000},"Outcome":{"Roll":7059,"Won":true,"Payout":1.98}}`,
		`{"Bet":{"Target":49.99,"Stake":1000000},"Outcome":{"Roll":7059,"Won":true,"Payout":1980000}}`,
		`{"Bet":{"Target":4999,"Stake":1000000},"Outcome":{"Roll":70.59,"Won":true,"Payout":1980000}}`,
	} {
		var receipt Receipt
		if err := json.Unmarshal([]byte(input), &receipt); err == nil {

			t.Fatalf("accepted a fractional number in %s", input)
		}
	}
}

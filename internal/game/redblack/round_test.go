package redblack

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"math"
	"math/big"
	"reflect"
	"testing"

	"miniroll/internal/fairness"
)

const replayReceiptJSON = `{"Proof":{"RoundCommitment":{"GameID":"red-black","RoundID":"1445fdf508499c7aa44964a1686c8da3","ServerSeedHash":"49de050c406211ab2ee30b9036099bf3983cbbf51b175185323e87ec89247c80"},"PlayerSeed":"7b408b7cbdbbfbc2f898dbabec6ac7355f3827459dc53501fb699b42b95ce36a","ServerSeed":"f6fbe7001a0f26f75c446ddc77a13d24b0d970225ce11b3c167ee696a8593358"},"Stake":100250001,"Outcome":{"Steps":[{"Guess":"black","Card":{"Rank":"K","Suit":"clubs"}},{"Guess":"red","Card":{"Rank":"A","Suit":"hearts"}}],"EndReason":"cashOut","Payout":381578301}}`

func TestCompletesAndReplaysThePublishedRound(t *testing.T) {

	var expected Receipt
	if err := json.Unmarshal([]byte(replayReceiptJSON), &expected); err != nil {
		t.Fatal(err)
	}
	commitment := expected.Proof.RoundCommitment
	round := &Round{Commitment: commitment, serverSeed: decodeTestSeed(t, expected.Proof.ServerSeed)}
	playerSeed := decodeTestSeed(t, expected.Proof.PlayerSeed)
	if _, _, err := round.Draw(Black); err == nil {
		t.Fatal("drew before starting")
	}
	if _, err := round.CashOut(); err == nil {
		t.Fatal("cashed out before starting")
	}
	if err := round.Start(playerSeed, 999_999); err == nil {
		t.Fatal("accepted a stake below the minimum")
	}
	if err := round.Start(playerSeed, math.MaxInt64); err == nil {
		t.Fatal("accepted a stake whose first winning payout exceeds int64")
	}
	if guesses := round.GetAvailableGuesses(); len(guesses) != 0 {
		t.Fatalf("offered guesses after failed start: %+v", guesses)
	}
	if err := round.Start(playerSeed, expected.Stake); err != nil {
		t.Fatal(err)
	}
	if round.outcome.EndReason != "ongoing" {
		t.Fatalf("started round has end reason %q", round.outcome.EndReason)
	}
	if _, err := round.CashOut(); err == nil {
		t.Fatal("cashed out before a win")
	}

	guesses := round.GetAvailableGuesses()
	if len(guesses) != 2 || guesses[0].Color != Red || guesses[1].Color != Black {
		t.Fatalf("unexpected first guesses %+v", guesses)
	}
	first := guesses[1]
	if first.MatchingCards != 26 || first.RemainingCards != 52 || first.GetWinProbability() != 0.5 ||
		first.Multiplier.RatString() != "197/100" || first.Payout != 197_492_501 {
		t.Fatalf("unexpected first quote %+v", first)
	}
	if _, _, available := round.GetCashOutAmounts(); available {
		t.Fatal("offered cash-out before the first draw")
	}
	step, receipt, err := round.Draw(Black)
	if err != nil || receipt != nil || step != expected.Outcome.Steps[0] || !step.IsWin() {
		t.Fatalf("unexpected first draw %+v, receipt %+v, error %v", step, receipt, err)
	}
	if payout, netProfit, available := round.GetCashOutAmounts(); !available || payout != 197_492_501 || netProfit != 97_242_500 {
		t.Fatalf("cash-out amount %d, net profit %d, available %t", payout, netProfit, available)
	}
	guesses = round.GetAvailableGuesses()
	if len(guesses) != 2 || guesses[0].Color != Red {
		t.Fatalf("unexpected second guesses %+v", guesses)
	}
	second := guesses[0]
	if second.MatchingCards != 26 || second.RemainingCards != 51 || second.Multiplier.RatString() != "10047/5200" ||
		second.Payout != 381_578_301 || second.NetProfit != 281_328_300 {
		t.Fatalf("unexpected second quote %+v", second)
	}
	if _, _, err := round.Draw(Color("invalid")); err == nil {
		t.Fatal("accepted an invalid color")
	}
	step, receipt, err = round.Draw(Red)
	if err != nil || receipt != nil || step != expected.Outcome.Steps[1] {
		t.Fatalf("unexpected second draw %+v, receipt %+v, error %v", step, receipt, err)
	}
	completed, err := round.CashOut()
	if err != nil || !reflect.DeepEqual(completed, expected) || completed.GetNetProfit() != 281_328_300 {
		t.Fatalf("completed %+v, %v, want %+v", completed, err, expected)
	}
	if _, _, err := round.Draw(Red); err == nil {
		t.Fatal("drew again after revealing the seed")
	}
	if err := round.Start(playerSeed, expected.Stake); err == nil {
		t.Fatal("restarted a completed round")
	}

	for _, published := range []*fairness.RoundCommitment{&commitment, nil} {
		if _, err := completed.Verify(published); err != nil {
			t.Fatal(err)
		}
	}
}

func TestLosesTheEntireStakeOnAnIncorrectContinuation(t *testing.T) {

	var expected Receipt
	if err := json.Unmarshal([]byte(replayReceiptJSON), &expected); err != nil {
		t.Fatal(err)
	}
	round := &Round{Commitment: expected.Proof.RoundCommitment, serverSeed: decodeTestSeed(t, expected.Proof.ServerSeed)}
	if err := round.Start(decodeTestSeed(t, expected.Proof.PlayerSeed), expected.Stake); err != nil {
		t.Fatal(err)
	}
	if _, receipt, err := round.Draw(Black); err != nil || receipt != nil {
		t.Fatalf("first draw returned %+v, %v", receipt, err)
	}
	step, receipt, err := round.Draw(Black)
	if err != nil || step.Card.Color() != Red || receipt == nil ||
		receipt.Outcome.EndReason != lost || receipt.Outcome.Payout != 0 || len(receipt.Outcome.Steps) != 2 {
		t.Fatalf("losing draw returned %+v, %+v, %v", step, receipt, err)
	}
	if _, err := receipt.Verify(&round.Commitment); err != nil {
		t.Fatal(err)
	}
	if _, err := round.CashOut(); err == nil {
		t.Fatal("cashed out after a loss")
	}
}

func TestPaysOutWhenAWinningDrawExhaustsAColor(t *testing.T) {

	round := Round{
		deck: []Card{
			{Rank: "A", Suit: "hearts"},
			{Rank: "A", Suit: "spades"},
			{Rank: "K", Suit: "clubs"},
		},
		stake:   1_000_000,
		value:   big.NewRat(1_000_000, 1),
		outcome: Outcome{EndReason: ongoing},
	}
	step, receipt, err := round.Draw(Red)
	if err != nil || receipt == nil {
		t.Fatalf("draw returned step %+v, receipt %+v, error %v", step, receipt, err)
	}
	if receipt.Outcome.EndReason != "colorExhausted" || receipt.Outcome.Payout != 2_955_000 ||
		len(receipt.Outcome.Steps) != 1 || len(round.deck) != 2 {
		t.Fatalf("unexpected final outcome %+v with %d cards left", receipt.Outcome, len(round.deck))
	}
	if guesses := round.GetAvailableGuesses(); len(guesses) != 0 {
		t.Fatalf("offered guesses after automatic cash-out: %+v", guesses)
	}
	if _, _, err := round.Draw(Black); err == nil || len(round.deck) != 2 {
		t.Fatal("allowed another draw after automatic cash-out")
	}
	if _, err := round.CashOut(); err == nil {
		t.Fatal("allowed a second cash-out")
	}
}

func TestLosesWhenAnIncorrectGuessExhaustsAColor(t *testing.T) {

	round := Round{
		deck:    []Card{{Rank: "A", Suit: "hearts"}, {Rank: "A", Suit: "spades"}},
		value:   big.NewRat(1_000_000, 1),
		outcome: Outcome{EndReason: ongoing},
	}
	if _, receipt, err := round.Draw(Black); err != nil || receipt == nil || receipt.Outcome.EndReason != lost || receipt.Outcome.Payout != 0 {
		t.Fatalf("unexpected final receipt %+v, %v", receipt, err)
	}
}

func TestHandlesNextDrawPayoutLimits(t *testing.T) {

	var fixture Receipt
	if err := json.Unmarshal([]byte(replayReceiptJSON), &fixture); err != nil {
		t.Fatal(err)
	}
	serverSeed := decodeTestSeed(t, fixture.Proof.ServerSeed)
	playerSeed := decodeTestSeed(t, fixture.Proof.PlayerSeed)
	for _, test := range []struct {
		name      string
		stake     int64
		payout    int64
		automatic bool
	}{
		{"keeps the round open with one playable color", 2_390_000_000_000_000_000, 4_708_300_000_000_000_000, false},
		{"cashes out when both payouts would overflow", 4_000_000_000_000_000_000, 7_880_000_000_000_000_000, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			round := &Round{Commitment: fixture.Proof.RoundCommitment, serverSeed: serverSeed}
			if err := round.Start(playerSeed, test.stake); err != nil {
				t.Fatal(err)
			}
			step, receipt, err := round.Draw(Black)
			if err != nil || !step.IsWin() || (receipt != nil) != test.automatic {
				t.Fatalf("draw returned %+v, receipt %+v, error %v", step, receipt, err)
			}
			guesses := round.GetAvailableGuesses()
			if test.automatic {
				if len(guesses) != 0 || receipt.Outcome.EndReason != "payoutLimit" {
					t.Fatalf("got guesses %+v and end reason %q", guesses, receipt.Outcome.EndReason)
				}
				if _, _, available := round.GetCashOutAmounts(); available {
					t.Fatal("offered another cash-out after automatic cash-out")
				}
			} else {
				if len(guesses) != 1 || guesses[0].Color != Red {
					t.Fatalf("unexpected playable guesses %+v", guesses)
				}
				if _, _, err := round.Draw(Black); err == nil {
					t.Fatal("allowed the guess that would overflow")
				}
				completed, err := round.CashOut()
				if err != nil || completed.Outcome.EndReason != cashedOut {
					t.Fatalf("cash-out returned %+v, %v", completed, err)
				}
				receipt = &completed
			}
			if receipt.Outcome.Payout != test.payout || len(receipt.Outcome.Steps) != 1 {
				t.Fatalf("unexpected completed outcome %+v", receipt.Outcome)
			}
			if _, err := receipt.Verify(&round.Commitment); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestShufflesAllDistinctCardsAndBothColors(t *testing.T) {

	deck, err := shuffleDeck(bytes.NewReader(make([]byte, 51)))
	if err != nil {
		t.Fatal(err)
	}
	seen := make(map[Card]bool)
	reds := 0
	for _, card := range deck {
		if seen[card] {
			t.Fatalf("duplicate card %s", card)
		}
		seen[card] = true
		if card.Color() == Red {
			reds++
		}
	}
	if len(seen) != 52 || reds != 26 {
		t.Fatalf("got %d distinct cards and %d red cards", len(seen), reds)
	}
	if _, err := shuffleDeck(bytes.NewReader(nil)); err == nil {
		t.Fatal("shuffled with an empty stream")
	}
}

func TestRejectsTamperedReceipts(t *testing.T) {

	tests := map[string]func(*Receipt){
		"changes the guessed color": func(r *Receipt) { r.Outcome.Steps[0].Guess = Red },
		"changes the card rank":     func(r *Receipt) { r.Outcome.Steps[0].Card.Rank = "A" },
		"changes the card suit":     func(r *Receipt) { r.Outcome.Steps[0].Card.Suit = "spades" },
		"changes the end reason":    func(r *Receipt) { r.Outcome.EndReason = lost },
		"claims the round is open":  func(r *Receipt) { r.Outcome.EndReason = "ongoing" },
		"claims a payout limit":     func(r *Receipt) { r.Outcome.EndReason = "payoutLimit" },
		"changes the payout":        func(r *Receipt) { r.Outcome.Payout++ },
		"omits all guesses":         func(r *Receipt) { r.Outcome.Steps = nil },
		"claims too many guesses":   func(r *Receipt) { r.Outcome.Steps = make([]Step, deckSize) },
		"changes the server seed":   func(r *Receipt) { r.Proof.ServerSeed = r.Proof.PlayerSeed },
		"changes the round ID":      func(r *Receipt) { r.Proof.RoundCommitment.RoundID = "2445fdf508499c7aa44964a1686c8da3" },
	}
	for name, change := range tests {
		t.Run(name, func(t *testing.T) {
			var receipt Receipt
			if err := json.Unmarshal([]byte(replayReceiptJSON), &receipt); err != nil {
				t.Fatal(err)
			}
			commitment := receipt.Proof.RoundCommitment
			change(&receipt)
			if _, err := receipt.Verify(&commitment); err == nil {
				t.Fatal("verified a tampered receipt")
			}
		})
	}
}

// decodeTestSeed decodes a known replay input for use by the live round.
func decodeTestSeed(t *testing.T, text string) fairness.Seed {

	t.Helper()
	var seed fairness.Seed
	if _, err := hex.Decode(seed[:], []byte(text)); err != nil {
		t.Fatal(err)
	}

	return seed
}

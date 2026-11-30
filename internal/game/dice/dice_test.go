package dice

import (
	"math"
	"testing"
)

func TestQuotesStrictOddsAndRoundsPayoutDown(t *testing.T) {

	tests := []struct {
		name        string
		bet         Bet
		probability float64
		payout      int64
		profit      int64
		multiplier  string
	}{
		{"accepts a stake of exactly one USDC", Bet{Under, 50_00, 1_000_000}, 0.5, 1_980_000, 980_000, "99/50"},
		{"quotes Under", Bet{Under, 50_00, 100_000_000}, 0.5, 198_000_000, 98_000_000, "99/50"},
		{"quotes Over", Bet{Over, 50_00, 100_000_000}, 0.4999, 198_039_607, 98_039_607, "9900/4999"},
		{"rounds down to one millionth of USDC", Bet{Under, 50_00, 100_250_001}, 0.5, 198_495_001, 98_245_000, "99/50"},
		{"allows a break-even win", Bet{Under, 99_00, 100_000_000}, 0.99, 100_000_000, 0, "1"},
		{"handles one winning roll", Bet{Over, 99_98, 1_020_000}, 0.0001, 10_098_000_000, 10_096_980_000, "9900"},
		{"handles the maximum final payout", Bet{Over, 99, math.MaxInt64}, 0.99, math.MaxInt64, 0, "1"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			quote, err := NewQuote(test.bet)
			if err != nil {

				t.Fatal(err)
			}
			if probability := quote.GetWinProbability(); probability != test.probability {
				t.Fatalf("got win probability %g, want %g", probability, test.probability)
			}
			if quote.GetWinningPayout() != test.payout || quote.GetMultiplier().RatString() != test.multiplier {

				t.Fatalf("got %d payout and %s multiplier", quote.GetWinningPayout(), quote.GetMultiplier().RatString())
			}
			if profit := quote.GetWinningProfit(); profit != test.profit {

				t.Fatalf("got %d net profit, want %d", profit, test.profit)
			}
		})
	}
}

func TestCalculatesNetProfitFromPayout(t *testing.T) {

	bet := Bet{Stake: 100_250_001}
	for _, test := range []struct {
		name   string
		payout int64
		want   int64
	}{
		{"subtracts the stake on a win", 198_495_001, 98_245_000},
		{"reports a loss equal to the stake", 0, -100_250_001},
		{"reports zero at break-even", 100_250_001, 0},
	} {
		if got := bet.CalculateNetProfit(test.payout); got != test.want {

			t.Errorf("%s: got %d, want %d", test.name, got, test.want)
		}
	}
}

func TestRejectsInvalidBets(t *testing.T) {

	const validStake = 1_000_000

	tests := map[string]Bet{
		"rejects an unknown direction":               {"sideways", 50_00, validStake},
		"rejects a zero stake":                       {Under, 50_00, 0},
		"rejects a negative stake":                   {Under, 50_00, -1},
		"rejects a stake one subunit below one USDC": {Under, 50_00, validStake - 1},
		"rejects a target above 99.99":               {Over, 100_00, validStake},
		"rejects a negative target":                  {Under, -1, validStake},
		"rejects impossible Under":                   {Under, 0, validStake},
		"rejects impossible Over":                    {Over, 99_99, validStake},
		"rejects a winning Under payout below stake": {Under, 99_01, validStake},
		"rejects a winning Over payout below stake":  {Over, 98, validStake},
		"rejects a payout beyond int64":              {Under, 1, math.MaxInt64},
	}
	for name, bet := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := NewQuote(bet); err == nil {

				t.Fatal("accepted an invalid bet")
			}
		})
	}
}

func TestResolvesRollsAndLosesOnTies(t *testing.T) {

	for _, direction := range []Direction{Under, Over} {
		bet := Bet{direction, 50_00, 100_000_000}
		quote, err := NewQuote(bet)
		if err != nil {

			t.Fatal(err)
		}
		var wins int64
		var winningPayout int64 = 198_000_000
		if direction == Over {
			winningPayout = 198_039_607
		}
		for roll := int64(0); roll < outcomeCount; roll++ {
			wantWin := (direction == Under && roll < bet.Target) || (direction == Over && roll > bet.Target)
			var wantPayout int64
			if wantWin {
				wins++
				wantPayout = winningPayout
			}
			got, err := quote.resolve(roll)
			if err != nil || got != (Outcome{Roll: roll, Won: wantWin, Payout: wantPayout}) {

				t.Fatalf("%s %d resolved to %+v, %v", direction, roll, got, err)
			}
		}
		wantProbability := float64(wins) / outcomeCount
		if probability := quote.GetWinProbability(); probability != wantProbability {

			t.Fatalf("%s counted a win probability of %g, quoted %g", direction, wantProbability, probability)
		}
		for _, roll := range []int64{-1, outcomeCount} {
			if _, err := quote.resolve(roll); err == nil {

				t.Fatalf("accepted invalid roll %d", roll)
			}
		}
	}
}

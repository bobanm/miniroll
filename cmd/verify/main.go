package main

import (
	"encoding/json"
	"fmt"
	"os"

	"miniroll/internal/fairness"
	"miniroll/internal/game"
	"miniroll/internal/game/dice"
	"miniroll/internal/game/redblack"
)

func main() {

	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stdout, "❌ Expected one JSON argument. Usage: verify '<receipt JSON>'")

		os.Exit(2)
	}

	receipt, err := decodeReceipt([]byte(os.Args[1]))
	if err != nil {
		fmt.Fprintln(os.Stdout, "❌ Could not decode receipt JSON ·", err)

		os.Exit(1)
	}

	if err := game.WriteVerificationReport(os.Stdout, receipt, nil); err != nil {
		fmt.Fprintln(os.Stdout, "❌", err)

		os.Exit(1)
	}
}

// decodeReceipt reads the game identifier and decodes the JSON into that game's receipt.
func decodeReceipt(data []byte) (game.VerifiableReceipt, error) {

	// 1. Get the game name from provided raw JSON data
	var header struct {
		Proof fairness.Proof
	}
	if err := json.Unmarshal(data, &header); err != nil {

		return nil, err
	}

	// 2. Initialize appropriate receipt to hold JSON data
	var receipt game.VerifiableReceipt
	switch gameName := header.Proof.RoundCommitment.Game; gameName {
	case dice.GameName:
		receipt = &dice.Receipt{}
	case redblack.GameName:
		receipt = &redblack.Receipt{}
	default:

		return nil, fmt.Errorf("unsupported receipt game %q", gameName)
	}

	// 3. Unmarshal provided raw JSON data into the receipt
	if err := json.Unmarshal(data, receipt); err != nil {

		return nil, err
	}

	return receipt, nil
}

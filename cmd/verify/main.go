package main

import (
	"encoding/json"
	"fmt"
	"os"

	"miniroll/internal/game/dice"
)

func main() {

	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stdout, "❌ Expected one JSON argument. Usage: verify '<receipt JSON>'")

		os.Exit(2)
	}

	var receipt dice.Receipt
	if err := json.Unmarshal([]byte(os.Args[1]), &receipt); err != nil {
		fmt.Fprintln(os.Stdout, "❌ Could not decode receipt JSON ·", err)

		os.Exit(1)
	}

	if err := receipt.WriteVerification(os.Stdout, nil); err != nil {
		fmt.Fprintln(os.Stdout, "❌", err)

		os.Exit(1)
	}
}

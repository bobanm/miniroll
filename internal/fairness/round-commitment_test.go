package fairness

import (
	"encoding/hex"
	"testing"
)

func TestEncodesStreamMessage(t *testing.T) {

	commitment := RoundCommitment{GameID: "dice", RoundID: "000102030405060708090a0b0c0d0e0f"}
	playerSeed := Seed{0: 0xaa, 31: 0xbb}
	const expectedMessage = "64696365" +
		"000102030405060708090a0b0c0d0e0f" +
		"aa000000000000000000000000000000000000000000000000000000000000bb" +
		"0000000000000000"

	message, err := commitment.encodeStreamMessage(playerSeed)
	if err != nil {

		t.Fatal(err)
	}
	if got := hex.EncodeToString(message); got != expectedMessage {

		t.Fatalf("encoded stream message %s, want %s", got, expectedMessage)
	}
}

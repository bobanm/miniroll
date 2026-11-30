<img src="https://github.com/user-attachments/assets/86b1ee8b-5870-4c94-8fc2-e3a63a32602f" />

Miniroll is an interactive Go CLI for provably fair games.

The project provides two commands.

- `miniroll` lets you play Dice and Red & Black. It prints a receipt for each completed round and verifies it against the original round commitment.
- `verify` checks a saved receipt offline by replaying the round from the recorded seeds and choices and checking the outcome and payout.

## Randomness and precision

### Round randomness

Miniroll draws a fresh 32-byte server seed and a 16-byte round ID from the operating system's cryptographic random source. Before betting, it shows a round commitment containing the game identifier, round ID, and SHA-256 hash of the server seed. The player can supply text to hash with SHA-256 for the player seed or leave the input blank to generate a random seed. Miniroll reveals both seeds in the receipt once the round is complete.

Each round uses a deterministic stream of HMAC-SHA-256 digests. The server seed is the key. Each message concatenates the game identifier (`dice` or `red-black`), the raw round ID, the raw player seed, and an eight-byte big-endian counter starting at zero. The stream generates the next digest when it runs out of bytes. The receipt supplies the inputs needed to reconstruct the same stream.

The games use rejection sampling to turn those bytes into uniform choices. The sampler discards the incomplete group at the top of the candidate range before applying modulo. For Dice, two bytes give 65,536 possible candidates. Keeping only those below 60,000 gives each remainder modulo 10,000 exactly six candidates. That remainder is the roll in hundredths. Red & Black uses the same sampler to choose swap positions in its Fisher–Yates shuffle.

### Dice and USDC precision

Miniroll stores Dice targets and rolls as integer hundredths and USDC amounts as integer millionths. For example, `49.99` is stored as `4999`, and `1.25 USDC` is stored as `1250000`. This fixed-point representation avoids binary floating-point rounding in comparisons and payout calculations. The final payout rounds down once to a whole USDC subunit.

The CLI parses decimal input directly into scaled integers. It accepts up to two fractional digits for Dice targets and six for USDC stakes. Terminal quotes and results display Dice values and USDC amounts with two fractional digits. Receipt JSON retains the full integer values for verification.

## Architecture

| Package | Responsibility |
| --- | --- |
| `cmd/miniroll` | Starts the interactive CLI. |
| `cmd/verify` | Decodes a saved receipt and runs the appropriate game's verifier. |
| `internal/cli` | Handles menus, parses user input, and prints and verifies completed receipts against their original commitments. |
| `internal/fairness` | Implements seed commitments, deterministic HMAC streams, and unbiased sampling. |
| `internal/game` | Defines the logic shared among all games. |
| `internal/game/dice` | Owns Dice odds, payouts, round state, and receipt replay. |
| `internal/game/redblack` | Owns the deck, draw and cash-out rules, round state, and receipt replay. |
| `internal/decimal` | Parses and formats fixed-point values and defines USDC precision. |

## Run

Requires Go 1.24 or newer. Run this command from the project root.

```sh
go run ./cmd/miniroll
```

Build both commands into the ignored `bin/` directory.

```sh
go build -o bin/ ./cmd/...
./bin/miniroll
```

## Dice

Rolls range from `0.00` to `99.99` in steps of `0.01`. An **Under** bet wins only if the roll is strictly below the player's target. An **Over** bet wins only if the roll is strictly above it. A roll that exactly matches the target loses either bet.

The payout multiplier is `0.99 / win probability`, which gives a 1% house edge before rounding. A winning payout includes the stake. Net profit equals the payout minus the stake, calculated before rounding for display.

## Red & Black

Cards are drawn without replacement from a standard 52-card deck. The chance of a correct guess is the number of remaining cards of the chosen color divided by the total remaining. The **1.5% house edge applies on every draw**, so each winning step multiplies the current cash-out value by `0.985 / win probability`. All winning multipliers compound exactly before the final payout is rounded down.

Miniroll automatically cashes out at the amount already earned and explains why in two cases.

1. **Color exhaustion.** A winning draw leaves only one color in the deck, so the next card's color is certain.
2. **Compounding exceeds the payout limit.** After a win, both possible winning payouts for the next draw exceed the `int64` limit of about 9.22 trillion USDC. The receipt records `payoutLimit` as the end reason.

   For example, a 1 USDC stake grows to about 7.18 trillion USDC after 45 correct guesses alternating Red and Black, starting with Red. Another win would pay about 16.50 trillion USDC on Red or 12.37 trillion USDC on Black. Both exceed the limit, so Miniroll pays out the 7.18 trillion USDC already earned.

Miniroll offers a guess only if its winning payout fits within the limit. It rejects a starting stake if the first winning payout would overflow.

## Verify offline

Copy the **Receipt** JSON line between the dashed dividers and pass it as one quoted argument to `verify`.

```sh
./bin/verify '<receipt JSON>'
```

Both commands check the revealed server seed against its hash and replay the recorded choices to verify the outcome and payout. Miniroll also checks each completed receipt against the original commitment shown before play. When verifying a saved receipt offline, retain that commitment separately and compare it with `Proof.RoundCommitment` in the receipt.

Verification stops at the first failure. The standalone command exits with `0` for a consistent receipt, `1` for a verification or output error, and `2` for incorrect usage.

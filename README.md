# Miniroll

Miniroll is an interactive Go CLI for provably fair games.

It uses rejection sampling to avoid modulo bias when drawing a random number. For Dice, it reads the stream as consecutive unsigned 16-bit big-endian values. It skips values at or above 60,000 so each possible roll has exactly six candidate values. The first accepted value modulo 10,000 is the roll in hundredths. When a digest runs out, increment the counter and continue.

Miniroll verifies each round immediately after printing its receipt. The standalone `verify` command checks saved receipts.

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

### Play

Dice roll and USDC amounts are internally stored as integers, to preserve precision. They are formatted on input and output to user-friendly format with fractional digits.

1. Select **Dice**. The CLI displays the round commitment before taking any bet inputs.
2. Player can enter their own text which will be used to generate their player seed. Player can skip it too, in which case the app will generate a random player seed.
3. Choose Under or Over, enter a target and a stake of at least 1 USDC, and review the quote before confirming.
4. Miniroll prints the roll, payout, and net profit or loss. It then prints the receipt and verifies it against the original round commitment. It returns to the main menu on success and exits with an error if verification fails.

Rolls range from `0.00` to `99.99` in steps of `0.01`. Under and Over are strict, so a tie loses. The house edge is 1% before the payout is rounded down. The payout multiplier is `0.99 / win probability`.

**Payout** is the total USDC returned to the player. A winning payout includes the stake. The quote shows both the potential payout and net profit on a win. Net profit is the payout minus the stake, calculated before rounding for display. A payout of 198.00 USDC on a stake of 100.00 USDC gives a net profit of 98.00 USDC. A loss pays 0.00 USDC.

## Verify offline

Copy the **Receipt** JSON line between the dashed dividers and pass it as one quoted argument to `verify`.

```sh
./bin/verify '<receipt JSON>'
```

Both commands report the server seed hash, reconstructed roll, win status, and payout checks. Miniroll also compares the receipt with the original round commitment. Verification stops at the first failure. The standalone command exits with `0` for a consistent receipt, `1` for a verification or output error, and `2` for incorrect usage.

The receipt contains the round commitment, seeds, bet, and outcome. The standalone verifier checks that the revealed server seed hashes to `ServerSeedHash` and that the roll and payout follow from the recorded inputs. To verify which commitment was shown before play, retain the **Round commitment** separately and compare it with `Proof.RoundCommitment` in the receipt.

Receipt JSON stores `Target` and `Roll` as non-negative integer hundredths, so `7059` means 70.59. It stores `Stake` and `Payout` as integer millionths of USDC, so `1000000` means 1 USDC.

For an independent implementation, each HMAC-SHA-256 digest uses the decoded 32-byte server seed as its key. Its message concatenates ASCII `dice`, the decoded 16-byte round ID, the decoded 32-byte player seed, and an eight-byte big-endian counter starting at zero.

This example receipt reconstructs `70.59`. A stake of 100.250001 USDC at `1.98x` pays 198.495001 USDC after rounding down to the smallest unit. The terminal shows 198.50 USDC.

```json
{"Proof":{"RoundCommitment":{"Game":"dice","RoundID":"1445fdf508499c7aa44964a1686c8da3","ServerSeedHash":"49de050c406211ab2ee30b9036099bf3983cbbf51b175185323e87ec89247c80"},"PlayerSeed":"7b408b7cbdbbfbc2f898dbabec6ac7355f3827459dc53501fb699b42b95ce36a","ServerSeed":"f6fbe7001a0f26f75c446ddc77a13d24b0d970225ce11b3c167ee696a8593358"},"Bet":{"Direction":"over","Target":4999,"Stake":100250001},"Outcome":{"Roll":7059,"Won":true,"Payout":198495001}}
```

## Develop

`cmd/miniroll` starts the interactive menu in `internal/cli`. The optional `cmd/verify` command reads saved receipts. Both use `internal/game/dice` for receipt verification and reporting. That package also owns Dice rules and round state. `internal/fairness` owns seed commitments, digest generation, and unbiased bounded sampling for any game.

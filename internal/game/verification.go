package game

import (
	"fmt"
	"io"

	"miniroll/internal/fairness"
)

// VerifiableReceipt replays a game's receipt and returns its successful checks.
type VerifiableReceipt interface {
	Verify(publishedCommitment *fairness.RoundCommitment) ([]string, error)
}

// WriteVerificationReport verifies the receipt and prints its successful checks.
// It returns the first write error or the verification failure.
func WriteVerificationReport(output io.Writer, receipt VerifiableReceipt, publishedCommitment *fairness.RoundCommitment) error {

	checks, verificationErr := receipt.Verify(publishedCommitment)
	for _, check := range checks {
		if _, err := fmt.Fprintf(output, "✅ %s\n", check); err != nil {

			return err
		}
	}
	if verificationErr != nil {

		return verificationErr
	}

	summary := "✅ Verified receipt consistency. Compare its round commitment with the one shown before the bet."
	if publishedCommitment != nil {
		summary = "✅ Receipt verified against the published round commitment"
	}
	_, err := fmt.Fprintln(output, summary)

	return err
}

package session

import (
	"strings"
	"testing"
)

// Regression coverage for the sendMessageWhenReady fail-open bug found while
// investigating the "composer wedge" production incidents (overnight
// 2026-07-25/26, sessions pointytooling-df, conductor-haven,
// pt-jenkins-hardening-brainstorm). Before this fix, sendMessageWhenReady's
// verify-retry loop fell through to an unconditional `return nil` once its
// 50-retry / 15s budget was exhausted, regardless of whether the message had
// actually been confirmed delivered. A message left sitting unsent in the
// composer was therefore reported to StartWithMessage / `agent-deck launch
// -m` callers as a clean success - the same defect class already fixed for
// a structurally identical verify loop in the sibling send/session-guard
// codebase (asheshgoplani/agent-deck#1701, #1413).
//
// classifyDeliverySettled is the pure decision function extracted from
// verifyDeliverySettled so this can be tested without a live tmux pane.

func TestClassifyDeliverySettled_ComposerStillHoldsMessage_ReturnsError(t *testing.T) {
	message := "please investigate the flaky test"
	// Simulate a pane whose composer still shows the typed-but-unsubmitted
	// message between the two divider lines CurrentComposerPrompt expects.
	pane := strings.Join([]string{
		"some earlier output",
		"──────────────────────────────",
		"❯ " + message,
		"──────────────────────────────",
	}, "\n")

	err := classifyDeliverySettled(pane, message)
	if err == nil {
		t.Fatal("expected an error when the composer still holds the unsent message, got nil (silent success)")
	}
}

func TestClassifyDeliverySettled_UnsentPasteMarker_ReturnsError(t *testing.T) {
	message := strings.Repeat("x", 200) // long enough to trigger a pasted-text marker in practice
	pane := strings.Join([]string{
		"──────────────────────────────",
		"❯ [Pasted text #1 +89 lines]",
		"──────────────────────────────",
	}, "\n")

	err := classifyDeliverySettled(pane, message)
	if err == nil {
		t.Fatal("expected an error when an unsent-paste marker is still visible, got nil (silent success)")
	}
}

func TestClassifyDeliverySettled_EmptyComposer_ReturnsNil(t *testing.T) {
	message := "please investigate the flaky test"
	// A clear composer (e.g. a fast turn completed and cleared the prompt
	// before the final capture) must still report success.
	pane := strings.Join([]string{
		"assistant response text",
		"──────────────────────────────",
		"❯ ",
		"──────────────────────────────",
	}, "\n")

	err := classifyDeliverySettled(pane, message)
	if err != nil {
		t.Fatalf("expected nil for a cleared composer, got %v", err)
	}
}

func TestClassifyDeliverySettled_UnrelatedComposerText_ReturnsNil(t *testing.T) {
	message := "please investigate the flaky test"
	// Composer holds unrelated text (e.g. the operator started typing
	// something new) - not our unsent message, so this must not be treated
	// as a failed delivery.
	pane := strings.Join([]string{
		"──────────────────────────────",
		"❯ totally unrelated operator draft",
		"──────────────────────────────",
	}, "\n")

	err := classifyDeliverySettled(pane, message)
	if err != nil {
		t.Fatalf("expected nil when composer holds unrelated text, got %v", err)
	}
}

//go:build darwin && !ios

package darwin

import "testing"

// TestQuitReasonEndsSession tells the quit Apple Event of a logout, a
// restart or a shutdown from that of an ordinary quit (Dock > Quit,
// AppleScript), which carries no reason.
func TestQuitReasonEndsSession(t *testing.T) {
	load()
	code := func(s string) uint32 { return uint32(s[0])<<24 | uint32(s[1])<<16 | uint32(s[2])<<8 | uint32(s[3]) }
	quit := func(reason string) (ends bool) {
		withPool(func() {
			desc := class("NSAppleEventDescriptor")
			target := send(desc, "currentProcessDescriptor")
			const autoReturnID, anyTransaction = ^uintptr(0), 0 // kAutoGenerateReturnID (-1), kAnyTransactionID
			ev := send(desc, "appleEventWithEventClass:eventID:targetDescriptor:returnID:transactionID:",
				kCoreEventClass, kAEQuitApplication, uintptr(target), autoReturnID, anyTransaction)
			if reason != "" {
				send(ev, "setParamDescriptor:forKeyword:", uintptr(send(desc, "descriptorWithEnumCode:", uintptr(code(reason)))), uintptr(code("why?")))
			}
			ends = endsSession(ev)
		})
		return ends
	}
	for _, c := range []struct {
		reason string
		want   bool
	}{
		{"", false},
		{"logo", true},  // kAELogOut
		{"rlgo", true},  // kAEReallyLogOut
		{"rrst", true},  // kAEShowRestartDialog
		{"rest", true},  // kAERestart
		{"rsdn", true},  // kAEShowShutdownDialog
		{"shut", true},  // kAEShutDown
		{"quia", false}, // kAEQuitAll
		{"xxxx", false},
	} {
		if got := quit(c.reason); got != c.want {
			t.Errorf("reason %q: endsSession = %v, want %v", c.reason, got, c.want)
		}
	}
}

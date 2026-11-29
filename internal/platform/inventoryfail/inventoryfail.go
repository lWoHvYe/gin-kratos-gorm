// Package inventoryfail centralizes the message-carried inventory failure
// marker. Order and Payment both write/read it, so the D-11 escalation cannot
// drift from the errors the settlement flow actually produces.
package inventoryfail

import "strings"

// Marker is the stable, message-carried code for an inventory failure
// (ERRCODE-CLOSE-01: codes travel in messages, not on the wire enum).
const Marker = "INVENTORY_NOT_READY"

// Mark prefixes msg with the marker.
func Mark(msg string) string {
	return Marker + ": " + msg
}

// Is reports whether err carries the marker.
func Is(err error) bool {
	return err != nil && strings.Contains(err.Error(), Marker)
}

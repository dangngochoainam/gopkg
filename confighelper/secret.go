package confighelper

import (
	"fmt"
	"io"
)

const redacted = "***"

// Secret is a string that never prints its value. Call Reveal only where the
// value is handed to a client library.
type Secret string

func (Secret) String() string { return redacted }

func (Secret) MarshalJSON() ([]byte, error) { return []byte(`"` + redacted + `"`), nil }

// Format covers every verb: %d and %#v bypass String.
func (Secret) Format(f fmt.State, _ rune) { _, _ = io.WriteString(f, redacted) }

// Reveal returns the real value.
func (s Secret) Reveal() string { return string(s) }

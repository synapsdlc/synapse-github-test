// Package inside keeps the border of the core: it imports only what
// the list of the border test allows.
package inside

import "strings"

// Upper is here to use the import.
func Upper(s string) string { return strings.ToUpper(s) }

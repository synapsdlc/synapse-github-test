// Package outside breaks the border of the core: it reads a file. The
// border test has to fail it.
package outside

import "os"

// Read is here to use the import.
func Read(name string) ([]byte, error) { return os.ReadFile(name) }

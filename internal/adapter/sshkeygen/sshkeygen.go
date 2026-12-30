// Package sshkeygen is the adapter that signs an approval with the
// person's own SSH key, by the program ssh-keygen (PDR-0004). The key
// may be a file, stand in ssh-agent or live on a security key; the
// program asks the person for what it needs.
package sshkeygen

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"javafreedom.org/synapsdlc/internal/core"
)

// Signer signs with one key.
type Signer struct {
	// KeyFile is the private key, or the public key while the private
	// one is in ssh-agent.
	KeyFile string
	// Environ is the environment of the person, with the socket of the
	// agent where they use one.
	Environ []string
	// Stderr is where the program speaks to the person.
	Stderr io.Writer
}

// PublicKey reads the public key: from the file beside the private
// key with the ending .pub, or from the key file where that is the
// public key itself.
func (s Signer) PublicKey() (core.PublicKey, error) {
	// Both files are named where neither gives the key: the one that
	// is missing is not always the one the person named.
	var why []string
	for _, name := range []string{s.KeyFile + ".pub", s.KeyFile} {
		data, err := os.ReadFile(name) //nolint:gosec // G304: the key file the person names.
		if err != nil {
			why = append(why, err.Error())
			continue
		}
		fields := strings.Fields(string(data))
		if len(fields) < 2 {
			why = append(why, name+" holds no public key")
			continue
		}
		blob, err := base64.StdEncoding.DecodeString(fields[1])
		if err != nil {
			why = append(why, name+" holds no public key")
			continue
		}
		key, err := core.ParsePublicKey(blob)
		if err != nil || key.Type != fields[0] {
			// The file the person named holds a key, of a type that
			// does not count: that is the whole answer.
			if name == s.KeyFile && strings.HasPrefix(fields[0], "ssh-") && len(blob) > 0 {
				return core.PublicKey{}, fmt.Errorf("%s holds a key of the type %s, and an approval is signed with a key of the type %s or %s, or one of their sk forms on a hardware key", name, fields[0], core.KeyEd25519, core.KeyECDSA)
			}
			why = append(why, name+" holds no public key of a type that signs approvals")
			continue
		}
		return key, nil
	}
	return core.PublicKey{}, fmt.Errorf("no public key for %s: %s", s.KeyFile, strings.Join(why, "; "))
}

// Sign signs the bytes in the namespace and returns the signature in
// its armour.
func (s Signer) Sign(namespace string, signed []byte) ([]byte, error) {
	//nolint:gosec // G204: the program is ssh-keygen, and the key file is the person's.
	cmd := exec.Command("ssh-keygen", "-Y", "sign", "-f", s.KeyFile, "-n", namespace)
	cmd.Env = s.Environ
	cmd.Stdin = bytes.NewReader(signed)
	cmd.Stderr = s.Stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("ssh-keygen did not sign: %w", err)
	}
	return out, nil
}

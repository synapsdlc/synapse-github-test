package sshkeygen

import (
	"bytes"
	"encoding/base64"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The adapter that signs, tried without the command above it: where
// it reads the public key, and that ssh-keygen takes what it signed.

// newKey has ssh-keygen make a key without a passphrase and returns
// the file of the private key and the line of the public one.
func newKey(t *testing.T, kind string) (file, line string) {
	t.Helper()
	file = filepath.Join(t.TempDir(), "key")
	//nolint:gosec // G204: ssh-keygen with the arguments of the test.
	if out, err := exec.Command("ssh-keygen", "-q", "-t", kind, "-N", "", "-C", "a comment", "-f", file).CombinedOutput(); err != nil {
		t.Fatalf("ssh-keygen made no key: %v\n%s", err, out)
	}
	pub, err := os.ReadFile(file + ".pub") //nolint:gosec // G304: the key the test had made.
	if err != nil {
		t.Fatal(err)
	}
	return file, string(pub)
}

func write(t *testing.T, name, content string) {
	t.Helper()
	if err := os.WriteFile(name, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestThePublicKeyStandsBesideThePrivateOne(t *testing.T) {
	for kind, name := range map[string]string{"ed25519": "ssh-ed25519", "ecdsa": "ecdsa-sha2-nistp256"} {
		file, line := newKey(t, kind)
		key, err := Signer{KeyFile: file}.PublicKey()
		if err != nil {
			t.Fatalf("%s: %v", kind, err)
		}
		fields := strings.Fields(line)
		if key.Type != name || fields[0] != name || base64.StdEncoding.EncodeToString(key.Blob) != fields[1] {
			t.Errorf("%s: the key read is %s %x, the file holds %s", kind, key.Type, key.Blob, line)
		}
	}
}

// With the private key in ssh-agent the person names the public key.
func TestTheKeyFileMayBeThePublicKey(t *testing.T) {
	file, line := newKey(t, "ed25519")
	alone := filepath.Join(t.TempDir(), "id.pub")
	write(t, alone, line)
	key, err := Signer{KeyFile: alone}.PublicKey()
	if err != nil {
		t.Fatal(err)
	}
	beside, err := Signer{KeyFile: file}.PublicKey()
	if err != nil {
		t.Fatal(err)
	}
	if key.Type != beside.Type || !bytes.Equal(key.Blob, beside.Blob) {
		t.Error("the public key alone is read as another key than beside the private one")
	}
}

// A file beside the key that holds no key does not hide a key file
// that is the public key itself.
func TestAPublicKeyFileThatHoldsNoKeyIsPassedOver(t *testing.T) {
	_, line := newKey(t, "ed25519")
	file := filepath.Join(t.TempDir(), "id")
	write(t, file, line)
	write(t, file+".pub", "nothing\n")
	if _, err := (Signer{KeyFile: file}).PublicKey(); err != nil {
		t.Error(err)
	}
}

func TestNoPublicKey(t *testing.T) {
	_, line := newKey(t, "ed25519")
	fields := strings.Fields(line)
	_, rsa := newKey(t, "rsa")
	dir := t.TempDir()
	for name, content := range map[string]string{
		"one word":             "ssh-ed25519\n",
		"empty":                "",
		"no base64":            "ssh-ed25519 !!!! comment\n",
		"another type":         rsa,
		"a type the key lacks": "ecdsa-sha2-nistp256 " + fields[1] + "\n",
		"a cut key":            "ssh-ed25519 " + fields[1][:len(fields[1])-8] + "\n",
	} {
		file := filepath.Join(dir, strings.ReplaceAll(name, " ", "-"))
		write(t, file+".pub", content)
		if key, err := (Signer{KeyFile: file}).PublicKey(); err == nil {
			t.Errorf("%s: read as a key of the type %s", name, key.Type)
		} else if !strings.Contains(err.Error(), file) {
			t.Errorf("%s: the error does not name the key file: %v", name, err)
		}
	}
	if _, err := (Signer{KeyFile: filepath.Join(dir, "absent")}).PublicKey(); err == nil {
		t.Error("a key file that is not there gave a key")
	}
}

func TestSshKeygenTakesTheSignature(t *testing.T) {
	for _, kind := range []string{"ed25519", "ecdsa"} {
		file, _ := newKey(t, kind)
		signed := []byte("what is approved\n")
		var said bytes.Buffer
		signer := Signer{KeyFile: file, Environ: []string{"PATH=" + os.Getenv("PATH")}, Stderr: &said}
		armour, err := signer.Sign("synapse-approval", signed)
		if err != nil {
			t.Fatalf("%s: %v\n%s", kind, err, said.String())
		}
		if !bytes.HasPrefix(armour, []byte("-----BEGIN SSH SIGNATURE-----\n")) {
			t.Fatalf("%s: no signature in its armour: %q", kind, armour)
		}
		signature := filepath.Join(t.TempDir(), "signature")
		write(t, signature, string(armour))
		for namespace, want := range map[string]bool{"synapse-approval": true, "git": false} {
			//nolint:gosec // G204: ssh-keygen with the arguments of the test.
			cmd := exec.Command("ssh-keygen", "-Y", "check-novalidate", "-n", namespace, "-s", signature)
			cmd.Stdin = bytes.NewReader(signed)
			out, err := cmd.CombinedOutput()
			if (err == nil) != want {
				t.Errorf("%s: ssh-keygen in the namespace %s: %v\n%s", kind, namespace, err, out)
			}
		}
	}
}

func TestNoSignatureWithoutTheKey(t *testing.T) {
	var said bytes.Buffer
	signer := Signer{KeyFile: filepath.Join(t.TempDir(), "absent"), Environ: []string{"PATH=" + os.Getenv("PATH")}, Stderr: &said}
	if armour, err := signer.Sign("synapse-approval", []byte("text")); err == nil {
		t.Errorf("a key that is not there signed: %q", armour)
	}
	if said.Len() == 0 {
		t.Error("what ssh-keygen said did not reach the person")
	}
}

// A private key without its public key beside it: the error names the
// file that is not there, and not only the key file.
func TestAPrivateKeyWithoutItsPublicKeyNamesTheFileThatIsMissing(t *testing.T) {
	file, _ := newKey(t, "ed25519")
	if err := os.Remove(file + ".pub"); err != nil {
		t.Fatal(err)
	}
	_, err := (Signer{KeyFile: file}).PublicKey()
	if err == nil {
		t.Fatal("a private key alone gave a public key")
	}
	for _, want := range []string{file + ".pub: no such file or directory", file + " holds no public key"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the error does not say %q: %v", want, err)
		}
	}
	absent := filepath.Join(t.TempDir(), "absent")
	if _, err := (Signer{KeyFile: absent}).PublicKey(); err == nil || strings.Count(err.Error(), "no such file or directory") != 2 {
		t.Errorf("a key file that is not there: %v", err)
	}
}

// A key of a type that signs no approval, such as RSA, is named with
// its type and with the types that count; a file beside it that
// nobody named is not spoken of (the review before release 1.2.0).
func TestAKeyOfATypeThatDoesNotCountNamesTheTypes(t *testing.T) {
	_, rsa := newKey(t, "rsa")
	file := filepath.Join(t.TempDir(), "id_rsa.pub")
	write(t, file, rsa)
	_, err := (Signer{KeyFile: file}).PublicKey()
	if err == nil {
		t.Fatal("an RSA key was read as a key that signs approvals")
	}
	for _, word := range []string{file, "ssh-rsa", "ssh-ed25519", "ecdsa-sha2-nistp256"} {
		if !strings.Contains(err.Error(), word) {
			t.Errorf("the error does not say %q: %v", word, err)
		}
	}
	if strings.Contains(err.Error(), file+".pub") {
		t.Errorf("the error speaks of a file nobody named: %v", err)
	}
}

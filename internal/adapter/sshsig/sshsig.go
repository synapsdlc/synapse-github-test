// Package sshsig is the adapter that verifies the signature of an
// approval in Go, with the packages of the standard library alone
// (ADR-0004). The core has parsed the signature and held it to its
// one form (A2) before it comes here.
package sshsig

import (
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/binary"
	"math/big"
	"sync"

	"javafreedom.org/synapsdlc/internal/core"
)

// Verifier implements core.Verifier.
type Verifier struct{}

// Verify says whether the signature was made over the signed bytes
// with the key it holds, in its namespace.
func (Verifier) Verify(sig core.Signature, signed []byte) (bool, error) {
	if sig.Hash != "sha512" {
		return false, nil
	}
	digest := sha512.Sum512(signed)
	// What OpenSSH signs: the namespace and the hash of the message.
	blob := []byte("SSHSIG")
	blob = appendString(blob, []byte(sig.Namespace))
	blob = appendString(blob, nil)
	blob = appendString(blob, []byte(sig.Hash))
	blob = appendString(blob, digest[:])

	fields := fieldsOf(sig.Key.Blob)
	if len(fields) < 2 {
		return false, nil
	}
	message := blob
	if sig.Key.SecurityKey() {
		// A security key signs the hash of its application, its
		// flags, its counter and the hash of the message.
		application := sha256.Sum256(fields[len(fields)-1])
		inner := sha256.Sum256(blob)
		message = append([]byte{}, application[:]...)
		message = append(message, sig.Flags)
		message = binary.BigEndian.AppendUint32(message, sig.Counter)
		message = append(message, inner[:]...)
	}
	switch sig.Key.Type {
	case core.KeyEd25519, core.KeyEd25519SK:
		if len(fields[1]) != ed25519.PublicKeySize {
			return false, nil
		}
		if !primeOrder(fields[1]) {
			// Anyone can write a signature that verifies under such a
			// key, and OpenSSH verifies it as well.
			return false, nil
		}
		return ed25519.Verify(ed25519.PublicKey(fields[1]), message, sig.Value), nil
	case core.KeyECDSA, core.KeyECDSASK:
		if len(fields) < 3 {
			return false, nil
		}
		key, err := ecdsa.ParseUncompressedPublicKey(elliptic.P256(), fields[2])
		if err != nil {
			return false, nil
		}
		numbers := fieldsOf(sig.Value)
		if len(numbers) != 2 {
			return false, nil
		}
		hash := sha256.Sum256(message)
		return ecdsa.Verify(key, hash[:], new(big.Int).SetBytes(numbers[0]), new(big.Int).SetBytes(numbers[1])), nil
	}
	return false, nil
}

func appendString(b, s []byte) []byte {
	b = binary.BigEndian.AppendUint32(b, uint32(len(s))) //nolint:gosec // G115: a field of a signature or a key, far below 4 GB.
	return append(b, s...)
}

// fieldsOf splits bytes into their length-prefixed fields; nil where
// they are no such fields.
func fieldsOf(b []byte) [][]byte {
	var fields [][]byte
	for len(b) > 0 {
		if len(b) < 4 {
			return nil
		}
		n := int(binary.BigEndian.Uint32(b))
		if n < 0 || len(b)-4 < n {
			return nil
		}
		fields = append(fields, b[4:4+n])
		b = b[4+n:]
	}
	return fields
}

// The curve of Ed25519: -x² + y² = 1 + d·x²·y² over the field of
// 2^255 - 19 elements, and the order of the group its keys are in.
var (
	edP     = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 255), big.NewInt(19))
	edD     = edNumber("37095705934669439343138083508754565189542113879843219016388785533085940283555")
	edOrder = edNumber("7237005577332262213973186563042994240857116359379907606001950938285454250989")

	edMu    sync.Mutex
	edKnown = map[[ed25519.PublicKeySize]byte]bool{}
)

func edNumber(decimal string) *big.Int {
	n, _ := new(big.Int).SetString(decimal, 10)
	return n
}

// Usable says whether any signature can verify under the key: an
// Ed25519 key is a point of prime order, an ECDSA key a point of its
// curve.
func (Verifier) Usable(key core.PublicKey) bool {
	fields := fieldsOf(key.Blob)
	switch key.Type {
	case core.KeyEd25519, core.KeyEd25519SK:
		return len(fields) >= 2 && len(fields[1]) == ed25519.PublicKeySize && primeOrder(fields[1])
	case core.KeyECDSA, core.KeyECDSASK:
		if len(fields) < 3 {
			return false
		}
		_, err := ecdsa.ParseUncompressedPublicKey(elliptic.P256(), fields[2])
		return err == nil
	}
	return false
}

// primeOrder says whether an encoded Ed25519 key is a point of prime
// order: a point of the curve that is not the neutral element and
// that the order of the group takes to it. The standard library does
// not ask this of a key. A key that fails has a part of small order,
// under which signatures verify that need no private key, or that the
// holder of another key can write.
func primeOrder(key []byte) bool {
	var id [ed25519.PublicKeySize]byte
	copy(id[:], key)
	edMu.Lock()
	known, ok := edKnown[id]
	edMu.Unlock()
	if ok {
		return known
	}
	result := edPrimeOrder(id)
	edMu.Lock()
	edKnown[id] = result
	edMu.Unlock()
	return result
}

func edPrimeOrder(key [ed25519.PublicKeySize]byte) bool {
	// The key is y in little-endian order; its highest bit is the
	// sign of x, which does not change the order of the point.
	b := key
	b[31] &= 0x7f
	for i, k := 0, len(b)-1; i < k; i, k = i+1, k-1 {
		b[i], b[k] = b[k], b[i]
	}
	y := new(big.Int).SetBytes(b[:])
	if y.Cmp(edP) >= 0 {
		return false // not the one encoding of its point
	}
	// x² = (y² - 1) / (d·y² + 1)
	yy := new(big.Int).Mul(y, y)
	u := new(big.Int).Sub(yy, big.NewInt(1))
	v := new(big.Int).Mul(edD, yy)
	v.Add(v, big.NewInt(1)).Mod(v, edP)
	xx := u.Mul(u, v.ModInverse(v, edP))
	xx.Mod(xx, edP)
	x := new(big.Int).ModSqrt(xx, edP)
	if x == nil {
		return false // no point of the curve
	}
	if x.Sign() == 0 && y.Cmp(big.NewInt(1)) == 0 {
		return false // the neutral element
	}
	// Multiply by the order, bit by bit from the top.
	px, py := x, y
	rx, ry := big.NewInt(0), big.NewInt(1)
	for i := edOrder.BitLen() - 1; i >= 0; i-- {
		rx, ry = edAdd(rx, ry, rx, ry)
		if edOrder.Bit(i) == 1 {
			rx, ry = edAdd(rx, ry, px, py)
		}
	}
	return rx.Sign() == 0 && ry.Cmp(big.NewInt(1)) == 0
}

// edAdd adds two points of the curve. The formula holds for every
// pair of points, also for a point and itself.
func edAdd(x1, y1, x2, y2 *big.Int) (*big.Int, *big.Int) {
	x1y2 := new(big.Int).Mul(x1, y2)
	x2y1 := new(big.Int).Mul(x2, y1)
	y1y2 := new(big.Int).Mul(y1, y2)
	x1x2 := new(big.Int).Mul(x1, x2)
	t := new(big.Int).Mul(x1x2, y1y2)
	t.Mul(t, edD).Mod(t, edP)
	one := big.NewInt(1)
	below := new(big.Int).Add(one, t)
	x3 := x1y2.Add(x1y2, x2y1)
	x3.Mul(x3, below.ModInverse(below, edP)).Mod(x3, edP)
	below = new(big.Int).Sub(one, t)
	below.Mod(below, edP)
	y3 := y1y2.Add(y1y2, x1x2)
	y3.Mul(y3, below.ModInverse(below, edP)).Mod(y3, edP)
	return x3, y3
}

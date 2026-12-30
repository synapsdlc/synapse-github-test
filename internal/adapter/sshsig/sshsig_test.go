package sshsig

import (
	"crypto/ed25519"
	"crypto/sha512"
	"encoding/hex"
	"math/big"
	"slices"
	"testing"

	"javafreedom.org/synapsdlc/internal/core"
)

// The arithmetic of the curve is written here by hand, because the
// standard library does not ask a key for its order. These tests hold
// it to the standard library and to the points that are known.

type encoded = [ed25519.PublicKeySize]byte

func fromHex(t *testing.T, s string) encoded {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil || len(b) != ed25519.PublicKeySize {
		t.Fatalf("%q is no encoded point", s)
	}
	return encoded(b)
}

// decode returns the point an encoding stands for, by the formula of
// the curve and not by the code under test; ok is false where it is
// no point.
func decode(e encoded) (x, y *big.Int, ok bool) {
	sign := uint(e[31] >> 7)
	e[31] &= 0x7f
	slices.Reverse(e[:])
	y = new(big.Int).SetBytes(e[:])
	yy := new(big.Int).Mul(y, y)
	u := new(big.Int).Sub(yy, big.NewInt(1))
	v := new(big.Int).Mul(edD, yy)
	v.Add(v, big.NewInt(1)).Mod(v, edP)
	xx := u.Mul(u, new(big.Int).ModInverse(v, edP))
	xx.Mod(xx, edP)
	x = new(big.Int).ModSqrt(xx, edP)
	if x == nil {
		return nil, nil, false
	}
	if x.Bit(0) != sign {
		x.Sub(edP, x).Mod(x, edP)
	}
	return x, y, true
}

func encode(x, y *big.Int) encoded {
	var e encoded
	y.FillBytes(e[:])
	slices.Reverse(e[:])
	if x.Bit(0) == 1 {
		e[31] |= 0x80
	}
	return e
}

// times adds a point k times to itself with edAdd.
func times(k, x, y *big.Int) (*big.Int, *big.Int) {
	rx, ry := big.NewInt(0), big.NewInt(1)
	for i := k.BitLen() - 1; i >= 0; i-- {
		rx, ry = edAdd(rx, ry, rx, ry)
		if k.Bit(i) == 1 {
			rx, ry = edAdd(rx, ry, x, y)
		}
	}
	return rx, ry
}

func neutral(x, y *big.Int) bool { return x.Sign() == 0 && y.Cmp(big.NewInt(1)) == 0 }

const basePoint = "5866666666666666666666666666666666666666666666666666666666666666"

// The public key of a seed is the base point times the number the
// seed gives. The addition of the adapter has to give the key that
// the standard library gives.
func TestTheAdditionGivesTheKeysOfTheStandardLibrary(t *testing.T) {
	bx, by, ok := decode(fromHex(t, basePoint))
	if !ok {
		t.Fatal("the base point is no point of the curve")
	}
	if !edPrimeOrder(fromHex(t, basePoint)) {
		t.Error("the base point is not of prime order")
	}
	for i := range 8 {
		seed := sha512.Sum512([]byte{byte(i)})
		private := ed25519.NewKeyFromSeed(seed[:ed25519.SeedSize])
		want := encoded(private.Public().(ed25519.PublicKey))
		h := sha512.Sum512(seed[:ed25519.SeedSize])
		h[0] &= 248
		h[31] &= 127
		h[31] |= 64
		number := h[:32]
		slices.Reverse(number)
		if got := encode(times(new(big.Int).SetBytes(number), bx, by)); got != want {
			t.Errorf("seed %d: the addition gives the key %x, the standard library %x", i, got, want)
		}
		if !edPrimeOrder(want) {
			t.Errorf("seed %d: a key of the standard library is not of prime order", i)
		}
		if !(Verifier{}).Usable(keyOf(want)) {
			t.Errorf("seed %d: a key of the standard library is not usable", i)
		}
	}
}

// The curve has eight points of small order. Each is a point that
// eight takes to the neutral element, and none is of prime order.
var smallOrder = []string{
	"0100000000000000000000000000000000000000000000000000000000000000", // order 1
	"ecffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff7f", // order 2
	"0000000000000000000000000000000000000000000000000000000000000000", // order 4
	"0000000000000000000000000000000000000000000000000000000000000080", // order 4
	"26e8958fc2b227b045c3f489f2ef98f0d5dfac05d3c63339b13802886d53fc05", // order 8
	"26e8958fc2b227b045c3f489f2ef98f0d5dfac05d3c63339b13802886d53fc85", // order 8
	"c7176a703d4dd84fba3c0b760d10670f2a2053fa2c39ccc64ec7fd7792ac037a", // order 8
	"c7176a703d4dd84fba3c0b760d10670f2a2053fa2c39ccc64ec7fd7792ac03fa", // order 8
}

func TestThePointsOfSmallOrder(t *testing.T) {
	seen := map[encoded]bool{}
	for _, point := range smallOrder {
		e := fromHex(t, point)
		x, y, ok := decode(e)
		if !ok {
			t.Errorf("%s is no point of the curve", point)
			continue
		}
		if encode(x, y) != e {
			t.Errorf("%s is not the one encoding of its point", point)
		}
		if !neutral(times(big.NewInt(8), x, y)) {
			t.Errorf("%s is no point of small order", point)
		}
		seen[e] = true
		if edPrimeOrder(e) {
			t.Errorf("%s counts as a point of prime order", point)
		}
		if (Verifier{}).Usable(keyOf(e)) {
			t.Errorf("%s counts as a usable key", point)
		}
	}
	if len(seen) != 8 {
		t.Errorf("%d points of small order, expected the eight of the curve", len(seen))
	}
}

// A key that is a key of prime order plus a point of small order
// verifies signatures as well that its holder did not write.
func TestAKeyWithAPartOfSmallOrder(t *testing.T) {
	seed := sha512.Sum512([]byte("a key"))
	honest := encoded(ed25519.NewKeyFromSeed(seed[:ed25519.SeedSize]).Public().(ed25519.PublicKey))
	hx, hy, _ := decode(honest)
	for _, point := range smallOrder[1:] {
		px, py, _ := decode(fromHex(t, point))
		mixed := encode(edAdd(hx, hy, px, py))
		if edPrimeOrder(mixed) {
			t.Errorf("the key with the part %s counts as a point of prime order", point)
		}
	}
}

// An encoding whose y is not below the prime is a second spelling of
// a point; so is the neutral element with the sign of x set. A y
// without an x is no point at all.
func TestAKeyInAnotherSpelling(t *testing.T) {
	for name, point := range map[string]string{
		"y is the prime":              "edffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff7f",
		"y is the prime and one":      "eeffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff7f",
		"y is the highest number":     "ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff7f",
		"the neutral element, signed": "0100000000000000000000000000000000000000000000000000000000000080",
	} {
		if edPrimeOrder(fromHex(t, point)) {
			t.Errorf("%s: %s counts as a point of prime order", name, point)
		}
	}
	for i := int64(2); ; i++ {
		e := encode(big.NewInt(0), big.NewInt(i))
		if _, _, ok := decode(e); !ok {
			if edPrimeOrder(e) {
				t.Errorf("y = %d is no point of the curve and counts as one of prime order", i)
			}
			break
		}
	}
}

func keyOf(e encoded) core.PublicKey {
	return core.PublicKey{Type: core.KeyEd25519, Blob: appendString(appendString(nil, []byte(core.KeyEd25519)), e[:])}
}

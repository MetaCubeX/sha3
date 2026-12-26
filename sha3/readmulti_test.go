// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build go1.24

package sha3

import (
	"bytes"
	"crypto/sha3"
	"testing"
)

// Compare the batches used by ExpandA and ExpandMask with independent XOFs.
func TestReadMultiMLDSA(t *testing.T) {
	for _, tc := range []struct {
		lanes, seedLen, outLen int
	}{
		{4, 32, 5 * 168}, {2, 32, 5 * 168},
		{4, 64, 576}, {5, 64, 640}, {7, 64, 640},
	} {
		seed := make([]byte, tc.seedLen)
		for i := range seed {
			seed[i] = byte(i)
		}
		s := make([]*SHAKE, tc.lanes)
		got := make([][]byte, tc.lanes)
		for i := range s {
			if tc.seedLen == 32 {
				s[i] = NewShake128()
			} else {
				s[i] = NewShake256()
			}
			s[i].Write(seed)
			s[i].Write([]byte{byte(i), 1})
			got[i] = make([]byte, tc.outLen)
		}
		ReadMulti(s, got)
		for i := range s {
			in := append(seed, byte(i), 1)
			var want []byte
			if tc.seedLen == 32 {
				want = sha3.SumSHAKE128(in, tc.outLen)
			} else {
				want = sha3.SumSHAKE256(in, tc.outLen)
			}
			if !bytes.Equal(got[i], want) {
				t.Fatalf("%+v, lane %d: output mismatch", tc, i)
			}
		}
	}
}

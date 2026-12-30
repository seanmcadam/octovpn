// SPDX-License-Identifier: GPL-2.0-only

package wire

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func FuzzDecode(f *testing.F) {
	dir := filepath.Join("..", "..", "testdata", "wire")
	entries, err := os.ReadDir(dir)
	if err != nil {
		f.Fatal(err)
	}
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".hex") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			f.Fatal(err)
		}
		b, err := decodeHex(string(raw))
		if err != nil {
			f.Fatal(err)
		}
		f.Add(b)
	}
	f.Add([]byte{})
	f.Add(make([]byte, 32))
	f.Fuzz(func(t *testing.T, b []byte) {
		var dst Frame
		err := Decode(&dst, b)
		if err != nil {
			return
		}
		if !sliceIn(dst.Payload, b) || !sliceIn(dst.Ext, b) || !sliceIn(dst.Data, b) {
			t.Fatal("decoded slice is outside the input buffer")
		}
		if !sliceIn(dst.Fragment.Bytes, b) || !sliceIn(dst.MTUProbe.Padding, b) {
			t.Fatal("typed slice is outside the input buffer")
		}
		for _, tlv := range dst.Extensions {
			if !sliceIn(tlv.Value, b) || !sliceIn(tlv.Padding, b) {
				t.Fatal("tlv slice is outside the input buffer")
			}
		}
		if int(dst.HeaderLen)+int(dst.PayloadLen) != len(b) {
			t.Fatal("accepted frame length mismatch")
		}
	})
}

func FuzzEncodeDecode(f *testing.F) {
	f.Add([]byte{1, 2, 3, 4}, uint16(1), uint64(1), uint32(1))
	f.Fuzz(func(t *testing.T, payload []byte, path uint16, packetID uint64, session uint32) {
		if session == 0 {
			session = 1
		}
		if packetID == 0 {
			packetID = 1
		}
		if len(payload) > MaxFrameSize-HeaderSize {
			payload = payload[:MaxFrameSize-HeaderSize]
		}
		src := Frame{
			Header: Header{
				Version:   Version1,
				Type:      TypeData,
				PathID:    path,
				PacketID:  packetID,
				Timestamp: 1,
				Session:   session,
			},
			Data: payload,
		}
		buf := make([]byte, MaxFrameSize)
		n, err := Encode(buf, &src)
		if err != nil {
			t.Fatal(err)
		}
		var dst Frame
		if err := Decode(&dst, buf[:n]); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(dst.Data, payload) {
			t.Fatal("payload mismatch")
		}
		out := make([]byte, MaxFrameSize)
		m, err := Encode(out, &dst)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(out[:m], buf[:n]) {
			t.Fatal("round-trip bytes differ")
		}
	})
}

func decodeHex(s string) ([]byte, error) {
	s = strings.Join(strings.Fields(s), "")
	out := make([]byte, len(s)/2)
	for i := 0; i < len(out); i++ {
		var v byte
		for j := 0; j < 2; j++ {
			c := s[i*2+j]
			v <<= 4
			switch {
			case c >= '0' && c <= '9':
				v |= c - '0'
			case c >= 'a' && c <= 'f':
				v |= c - 'a' + 10
			case c >= 'A' && c <= 'F':
				v |= c - 'A' + 10
			}
		}
		out[i] = v
	}
	return out, nil
}

func sliceIn(part, whole []byte) bool {
	if len(part) == 0 {
		return true
	}
	if len(whole) == 0 {
		return false
	}
	start := uintptr(0)
	_ = start
	// Compare addresses without importing unsafe in a way that panics:
	// a slice of whole must share the same backing array range.
	for i := range whole {
		if len(whole)-i >= len(part) && &whole[i] == &part[0] {
			return bytes.Equal(whole[i:i+len(part)], part)
		}
	}
	return false
}

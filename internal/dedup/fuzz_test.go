// SPDX-License-Identifier: GPL-2.0-only

package dedup

import (
	"testing"
)

func FuzzWindowAgainstMap(f *testing.F) {
	f.Add([]byte{1, 0, 0, 0, 1, 1, 0, 0, 0, 1})
	f.Add([]byte{1, 0, 0, 0, 0})
	f.Add([]byte{7, 0, 0, 0x10, 0, 7, 0, 0, 0x20, 0})
	f.Fuzz(func(t *testing.T, raw []byte) {
		w := mustWindow(t, nil)
		ref := newRef()
		for len(raw) >= 5 {
			session := uint32(raw[0])
			id := uint64(raw[1]) | uint64(raw[2])<<8 | uint64(raw[3])<<16 | uint64(raw[4])<<24
			raw = raw[5:]
			got := w.Check(session, id)
			want := ref.check(session, id)
			if got != want {
				t.Fatalf("session %d id %d: got %s want %s", session, id, got, want)
			}
		}
	})
}

type refWindow struct {
	session uint32
	have    bool
	highest uint64
	seen    map[uint64]struct{}
}

func newRef() *refWindow {
	return &refWindow{seen: map[uint64]struct{}{}}
}

func (r *refWindow) check(session uint32, id uint64) Verdict {
	if id == 0 {
		return VerdictInvalid
	}
	if !r.have {
		r.session = session
		r.have = true
		r.highest = id
		r.seen[id] = struct{}{}
		return New
	}
	if session != r.session {
		r.session = session
		r.seen = map[uint64]struct{}{id: {}}
		r.highest = id
		return VerdictSessionReset
	}
	if id > r.highest {
		if id-r.highest > Size {
			r.seen = map[uint64]struct{}{}
		} else {
			for seen := range r.seen {
				if id-seen >= Size {
					delete(r.seen, seen)
				}
			}
		}
		r.highest = id
		r.seen[id] = struct{}{}
		return New
	}
	if r.highest-id >= Size {
		return VerdictTooOld
	}
	if _, ok := r.seen[id]; ok {
		return VerdictDuplicate
	}
	r.seen[id] = struct{}{}
	return New
}

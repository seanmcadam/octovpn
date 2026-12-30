// SPDX-License-Identifier: GPL-2.0-only

package dedup

import "testing"

func BenchmarkCheckSequential(b *testing.B) {
	w, err := NewWindow(nil)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		w.Check(1, uint64(i)+1)
	}
}

func BenchmarkCheckDuplicate(b *testing.B) {
	w, err := NewWindow(nil)
	if err != nil {
		b.Fatal(err)
	}
	w.Check(1, 1)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w.Check(1, 1)
	}
}

func BenchmarkCheckSlide(b *testing.B) {
	w, err := NewWindow(nil)
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	id := uint64(1)
	for i := 0; i < b.N; i++ {
		w.Check(1, id)
		id += 64
	}
}

package matrix

import "testing"

func TestMaps(t *testing.T) {

	c := NewChildren()
	if c == nil {
		t.Error("Children")
	}

	nr := NewNameRouter()
	if nr == nil {
		t.Error("NR")
	}

	dr := NewDestRouter()
	if dr == nil {
		t.Error("DR")
	}

	dnr := NewDestNameRouter()
	if dnr == nil {
		t.Error("DNR")
	}

	nf := NewNameFunc()
	if nf == nil {
		t.Error("NF")
	}

	df := NewDestFunc()
	if df == nil {
		t.Error("DF")
	}

	dnf := NewDestNameFunc()
	if dnf == nil {
		t.Error("DNF")
	}
}

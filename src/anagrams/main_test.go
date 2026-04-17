package anagrams_test

import (
	"testing"

	"github.com/ArditZubaku/algos-prep/src/anagrams"
)

func TestCharCount(t *testing.T) {
	count := anagrams.CharCount("catss")

	one := 0
	two := 0

	for c := range count {
		switch count[c] {
		case 1:
			one++
		case 2:
			two++
		default:
			t.Fail()
		}
	}

	if one != 3 || two != 1 {
		t.Fail()
	}
}

func TestMainFunc(t *testing.T) {
	if a := anagrams.Main("night", "thing"); a != true {
		t.Fail()
	}

	if a := anagrams.Main("the eyes", "they see"); a != true {
		t.Fail()
	}
}

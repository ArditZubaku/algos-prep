package main

import (
	"github.com/ArditZubaku/algos-prep/src/anagrams"
	"github.com/ArditZubaku/algos-prep/src/isPrime"
	"github.com/ArditZubaku/algos-prep/src/max"
	mostfreqchar "github.com/ArditZubaku/algos-prep/src/mostFreqChar"
)

func main() {
	println(max.Main([]int{1, -5, 2, -4, 0, 10, 1, 12}))
	println(isPrime.Main(71))
	println(anagrams.Main("the eyes", "they see"))
	println(mostfreqchar.Main("potato"))
}

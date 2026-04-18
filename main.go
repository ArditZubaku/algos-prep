package main

import (
	"fmt"

	"github.com/ArditZubaku/algos-prep/src/anagrams"
	"github.com/ArditZubaku/algos-prep/src/intersection"
	"github.com/ArditZubaku/algos-prep/src/isPrime"
	linkedlistvalues "github.com/ArditZubaku/algos-prep/src/linkedListValues"
	"github.com/ArditZubaku/algos-prep/src/max"
	mostfreqchar "github.com/ArditZubaku/algos-prep/src/mostFreqChar"
	pairproduct "github.com/ArditZubaku/algos-prep/src/pairProduct"
	pairsum "github.com/ArditZubaku/algos-prep/src/pairSum"
	sumlist "github.com/ArditZubaku/algos-prep/src/sumList"
	sumnumrecursive "github.com/ArditZubaku/algos-prep/src/sumNumRecursive"
)

func main() {
	fmt.Println(max.Main([]int{1, -5, 2, -4, 0, 10, 1, 12}))                  // 12
	fmt.Println(isPrime.Main(71))                                             // true
	fmt.Println(anagrams.Main("the eyes", "they see"))                        // true
	fmt.Println(mostfreqchar.Main("potato"))                                  // o
	fmt.Printf("%+v\n", pairsum.Main([]int{4, 7, 9, 2, 5, 1}, 3))             // [3, 5]
	fmt.Printf("%+v\n", pairproduct.Main([]int{4, 7, 9, 2, 5, 1}, 5))         // [4, 5]
	fmt.Printf("%+v\n", intersection.Main([]int{4, 2, 1}, []int{1, 2, 4, 6})) // [1,2,4]
	fmt.Println(sumnumrecursive.Main(1, 2, 3, 4, 5))                          // 15
	fmt.Println(sumnumrecursive.Main(1))                                      // 1
	fmt.Println(linkedlistvalues.Main())                                      // [A B C D]
	fmt.Println(sumlist.Main(sumlist.CreateNodes()))                          // 10
	fmt.Println(sumlist.MainRecursive(sumlist.CreateNodes()))                 // 10
}

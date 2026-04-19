package main

import (
	"fmt"

	"github.com/ArditZubaku/algos-prep/src/anagrams"
	breadthfirstvalues "github.com/ArditZubaku/algos-prep/src/breadthFirstValues"
	connectedcomponentscount "github.com/ArditZubaku/algos-prep/src/connectedComponentsCount"
	depthfirstvalues "github.com/ArditZubaku/algos-prep/src/depthFirstValues"
	getnodevalue "github.com/ArditZubaku/algos-prep/src/getNodeValue"
	graphhaspath "github.com/ArditZubaku/algos-prep/src/graphHasPath"
	"github.com/ArditZubaku/algos-prep/src/intersection"
	"github.com/ArditZubaku/algos-prep/src/isPrime"
	lfucache "github.com/ArditZubaku/algos-prep/src/lfuCache"
	linkedlistfind "github.com/ArditZubaku/algos-prep/src/linkedListFind"
	linkedlistvalues "github.com/ArditZubaku/algos-prep/src/linkedListValues"
	lrucache "github.com/ArditZubaku/algos-prep/src/lruCache"
	"github.com/ArditZubaku/algos-prep/src/max"
	maxroottoleafpathsum "github.com/ArditZubaku/algos-prep/src/maxRootToLeafPathSum"
	mostfreqchar "github.com/ArditZubaku/algos-prep/src/mostFreqChar"
	pairproduct "github.com/ArditZubaku/algos-prep/src/pairProduct"
	pairsum "github.com/ArditZubaku/algos-prep/src/pairSum"
	reverselist "github.com/ArditZubaku/algos-prep/src/reverseList"
	sumlist "github.com/ArditZubaku/algos-prep/src/sumList"
	sumnumrecursive "github.com/ArditZubaku/algos-prep/src/sumNumRecursive"
	treeincludes "github.com/ArditZubaku/algos-prep/src/treeIncludes"
	treeminvalue "github.com/ArditZubaku/algos-prep/src/treeMinValue"
	treesum "github.com/ArditZubaku/algos-prep/src/treeSum"
	undirectedgraphpath "github.com/ArditZubaku/algos-prep/src/undirectedGraphPath"
	"github.com/ArditZubaku/algos-prep/src/util"
	zipperlist "github.com/ArditZubaku/algos-prep/src/zipperList"
)

func main() {
	fmt.Println(max.Main([]int{1, -5, 2, -4, 0, 10, 1, 12}))                                             // 12
	fmt.Println(isPrime.Main(71))                                                                        // true
	fmt.Println(anagrams.Main("the eyes", "they see"))                                                   // true
	fmt.Println(mostfreqchar.Main("potato"))                                                             // o
	fmt.Printf("%+v\n", pairsum.Main([]int{4, 7, 9, 2, 5, 1}, 3))                                        // [3, 5]
	fmt.Printf("%+v\n", pairproduct.Main([]int{4, 7, 9, 2, 5, 1}, 5))                                    // [4, 5]
	fmt.Printf("%+v\n", intersection.Main([]int{4, 2, 1}, []int{1, 2, 4, 6}))                            // [1,2,4]
	fmt.Println(sumnumrecursive.Main(1, 2, 3, 4, 5))                                                     // 15
	fmt.Println(sumnumrecursive.Main(1))                                                                 // 1
	fmt.Println(linkedlistvalues.Main())                                                                 // [A B C D]
	fmt.Println(sumlist.Main(util.CreateNodes(1, 2, 3, 4)))                                              // 10
	fmt.Println(sumlist.MainRecursive(util.CreateNodes(1, 2, 3, 4)))                                     // 10
	fmt.Println(linkedlistfind.Main(util.CreateNodes(1, 2, 3, 4), 1))                                    // true
	fmt.Println(linkedlistfind.Main(util.CreateNodes(5, 2, 3, 4), 1))                                    // false
	fmt.Println(linkedlistfind.MainRecursive(util.CreateNodes(1, 2, 3, 4), 1))                           // true
	fmt.Println(linkedlistfind.MainRecursive(util.CreateNodes(5, 2, 3, 4), 1))                           // false
	fmt.Println(getnodevalue.Main(util.CreateNodes(5, 2, 3, 4), 1))                                      // 2 (found value at index 1)
	fmt.Println(getnodevalue.Main(util.CreateNodes(5, 2, 3, 4), 10))                                     // -1 (not found)
	util.Traverse(reverselist.Main(util.CreateNodes(1, 2, 3)))                                           // [3,2,1]
	util.Traverse(reverselist.MainRecursive(util.CreateNodes(1, 2, 3), nil))                             // [3,2,1]
	util.Traverse(zipperlist.Main(util.CreateNodes('A', 'B', 'C'), util.CreateNodes('Q', 'R')))          // A->Q->B->R->C
	util.Traverse(zipperlist.MainRecursive(util.CreateNodes('A', 'B', 'C'), util.CreateNodes('Q', 'R'))) // A->Q->B->R->C
	util.PrintTree(util.CreateBinaryTree(1, 2, 3, 4, 5))                                                 // prints the tree
	tree := util.CreateBinaryTree('a', 'b', 'c', 'd', 'e', 'f')                                          //
	util.PrintTree(tree)                                                                                 // prints the tree
	fmt.Printf("%c\n", depthfirstvalues.Main(tree))                                                      // a b d e c f
	fmt.Printf("%c\n", breadthfirstvalues.Main(tree))                                                    // a b c d e f
	fmt.Printf("%c\n", breadthfirstvalues.Main2(tree))                                                   // a b c d e f
	numTree := util.CreateBinaryTree(1, 2, 3, 4, 5)                                                      //
	util.PrintTree(numTree)                                                                              //
	fmt.Printf("%d\n", treesum.Main(numTree))                                                            // 15
	fmt.Printf("%t\n", treeincludes.BFS(numTree, 5))                                                     // true
	fmt.Printf("%t\n", treeincludes.DFS(numTree, 5))                                                     // true
	fmt.Printf("%t\n", treeincludes.Recursive(numTree, 5))                                               // true
	fmt.Printf("%d\n", treeminvalue.BFS(numTree))                                                        // 1
	fmt.Printf("%d\n", treeminvalue.DFS(numTree))                                                        // 1
	fmt.Printf("%d\n", treeminvalue.Recursive(numTree))                                                  // 1
	fmt.Printf("%d\n", maxroottoleafpathsum.Recursive(util.CreateBinaryTree(1, 2, 3, 4, 5)))             // 8
	util.GraphDepthFirstPrint(util.TestGraph, "a")                                                       //
	util.GraphDepthFirstRecursivePrint(util.TestGraph, "a")                                              //
	fmt.Println()                                                                                        //
	util.GraphBreadthFirstPrint(util.TestGraph, "a")                                                     //
	fmt.Println(graphhaspath.BFS(util.TestGraph, "a", "d"))                                              // true
	fmt.Println(graphhaspath.Recursive(util.TestGraph, "a", "d"))                                        // true
	fmt.Println(undirectedgraphpath.Main())                                                              // true
	fmt.Println(connectedcomponentscount.Main(util.TestGraph))                                           // 3
	fmt.Println("---LRU CACHE---")
	lrucache.Main()
	fmt.Println("---------------")
	fmt.Println("---LFU CACHE---")
	lfucache.Main()
	fmt.Println("---------------")
	print("finish")
}

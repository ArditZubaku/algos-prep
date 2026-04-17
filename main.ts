import { anagram } from "./src/anagrams";
import { isPrime } from "./src/isPrime";
import { maxValue } from "./src/max";
import { mostFreqChar } from "./src/mostFreqChar";
import { pairProduct } from "./src/pairProduct";
import { pairSum } from "./src/pairSum";

console.log(maxValue([1, -5, 2, -4, 0, 10, 1, 12])); // 12
console.log(isPrime(71)); // true
console.log(anagram("the eyes", "they see")); // true
console.log(mostFreqChar("potato")); // 0
console.log(pairSum([4, 7, 9, 2, 5, 1], 3)); // [3, 5]
console.log(pairProduct([4, 7, 9, 2, 5, 1], 5)); // [4, 5]

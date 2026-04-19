package main

import "fmt"

func isValidParentheses(s string) bool {
	if len(s) == 0 {
		return true
	}

	stack := make([]rune, 0, len(s))

	pairs := map[rune]rune{
		')': '(',
		']': '[',
		'}': '{',
	}

	for _, ch := range s {
		switch ch {
		case '(', '[', '{':
			stack = append(stack, ch)
		case ')', ']', '}':
			if len(stack) == 0 {
				return false
			}

			top := len(stack) - 1
			current := stack[top] // read
			stack = stack[:top]   // pop

			if current != pairs[ch] {
				return false
			}
		default:
			// ignore invalid characters or whatever else
			return false
		}
	}

	return len(stack) == 0
}

func main() {
	tests := []string{
		"()",
		"()[]{}",
		"(]",
		"([{}])",
		"(((()",
		"",
	}

	for _, t := range tests {
		fmt.Printf("%s -> %v\n", t, isValidParentheses(t))
	}
}

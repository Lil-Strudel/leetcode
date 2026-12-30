package solution

import (
	"sort"
	"strconv"
	"unicode"
)

type Token int

const (
	EOF = iota
	ILLEGAL

	ELEMENT // Elements H, He
	COUNT   // 1, 23
	LPAREN  // (
	RPAREN  // )
)

var tokens = []string{
	EOF:     "EOF",
	ILLEGAL: "ILLEGAL",

	ELEMENT: "ELEMENT",
	COUNT:   "COUNT",
	LPAREN:  "(",
	RPAREN:  ")",
}

func (t Token) String() string {
	return tokens[t]
}

type LexedToken struct {
	token   Token
	literal string
}

func lexFormula(_formula string) []LexedToken {
	tokens := []LexedToken{}

	formula := []rune(_formula)

	var buffer string
	for i := 0; i < len(formula); i++ {
		rune := formula[i]

		if rune == '(' {
			tokens = append(tokens, LexedToken{LPAREN, "("})
			continue
		}

		if rune == ')' {
			tokens = append(tokens, LexedToken{RPAREN, ")"})
			continue
		}

		var nextRune int32
		if (i + 1) < len(formula) {
			nextRune = formula[i+1]
		}

		if unicode.IsDigit(rune) {
			if unicode.IsDigit(nextRune) {
				buffer += string(rune)
				continue
			}

			tokens = append(tokens, LexedToken{COUNT, buffer + string(rune)})
			buffer = ""
			continue
		}

		if unicode.IsUpper(rune) {
			if len(buffer) > 0 {
				tokens = append(tokens, LexedToken{ELEMENT, buffer})
				buffer = ""
			}

			if unicode.IsLower(nextRune) {
				buffer += string(rune)
				continue
			}

			tokens = append(tokens, LexedToken{ELEMENT, string(rune)})
			continue
		}

		if unicode.IsLower(rune) {
			if unicode.IsLower(nextRune) {
				buffer += string(rune)
				continue
			}

			tokens = append(tokens, LexedToken{ELEMENT, buffer + string(rune)})
			buffer = ""
			continue
		}

	}

	return tokens
}

func getCount(tokens []LexedToken) map[string]int {
	symbolCount := make(map[string]int)

	for i := 0; i < len(tokens); i++ {
		currentToken := tokens[i]

		if currentToken.token == COUNT {
			continue
		}

		if currentToken.token == LPAREN {
			parenCount := 1
			closingParenIndex := 0

			for j := i + 1; j < len(tokens); j++ {
				iteratedToken := tokens[j]
				if iteratedToken.token == LPAREN {
					parenCount++
				}

				if iteratedToken.token == RPAREN {
					parenCount--
				}

				if parenCount == 0 {
					closingParenIndex = j
					break
				}
			}
			if closingParenIndex == 0 {
				panic("Invalid Formula")
			}

			subTokens := tokens[i+1 : closingParenIndex]
			subCount := getCount(subTokens)

			var nextToken LexedToken
			if (closingParenIndex + 1) < len(tokens) {
				nextToken = tokens[closingParenIndex+1]
			}

			modifier := 1
			if nextToken.token == COUNT {
				s, err := strconv.Atoi(nextToken.literal)
				if err != nil {
					panic("Invalid Formula")
				}

				modifier = s
			}

			for k, v := range subCount {
				if _, ok := symbolCount[k]; ok {
					symbolCount[k] += v * modifier
				} else {
					symbolCount[k] = v * modifier
				}
			}

			i = closingParenIndex
			continue
		}

		var nextToken LexedToken
		if (i + 1) < len(tokens) {
			nextToken = tokens[i+1]
		}

		modifier := 1
		if nextToken.token == COUNT {
			s, err := strconv.Atoi(nextToken.literal)
			if err != nil {
				panic("Invalid Formula")
			}

			modifier = s
		}

		if _, ok := symbolCount[currentToken.literal]; ok {
			symbolCount[currentToken.literal] += modifier
		} else {
			symbolCount[currentToken.literal] = modifier
		}

	}
	return symbolCount
}

func countOfAtoms(formula string) string {
	tokens := lexFormula(formula)

	count := getCount(tokens)

	keys := make([]string, len(count))
	i := 0
	for k := range count {
		keys[i] = k
		i++
	}

	sort.Strings(keys)

	result := ""
	for _, k := range keys {
		result += k
		if count[k] > 1 {
			result += strconv.Itoa(count[k])
		}
	}

	return result
}

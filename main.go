package main

import (
	"fmt"
	"strconv"
	"strings"
)

type Token struct {
	Type  string
	Value string
}

func tokenize(input string) []Token {
	var tokens []Token
	input = strings.TrimSpace(input)

	for i := 0; i < len(input); {
		ch := input[i]

		// skip spaces
		if ch == ' ' {
			i++
			continue
		}

		// Numbers
		if ch >= '0' && ch <= '9' {
			start := i
			for i < len(input) && input[i] >= '0' && input[i] <= '9' {
				i++
			}
			tokens = append(tokens, Token{"NUMBER", input[start:i]})
			continue
		}

		// Operators
		switch ch {
		case '+':
			tokens = append(tokens, Token{"PLUS", "+"})
		case '-':
			tokens = append(tokens, Token{"MINUS", "-"})
		case '*':
			tokens = append(tokens, Token{"MULT", "*"})
		case '/':
			tokens = append(tokens, Token{"DIV", "/"})
		}
		i++
	}

	return tokens
}

type Node struct {
	Type     string
	Value    int
	Operator string
	Left     *Node
	Right    *Node
}

func parse(tokens []Token) *Node {
	if len(tokens) == 0 {
		return nil
	}

	val, _ := strconv.Atoi(tokens[0].Value)
	result := &Node{Type: "number", Value: val}

	for i := 1; i < len(tokens); i += 2 {
		if i+1 >= len(tokens) {
			break
		}

		op := tokens[i].Value
		nextVal, _ := strconv.Atoi(tokens[i+1].Value)

		result = &Node{
			Type:     "operation",
			Operator: op,
			Left:     result,
			Right:    &Node{Type: "number", Value: nextVal},
		}
	}
	return result
}

func evaluate(node *Node) int {
	if node.Type == "number" {
		return node.Value
	}

	left := evaluate(node.Left)
	right := evaluate(node.Right)

	switch node.Operator {
	case "+":
		return left + right
	case "-":
		return left - right
	case "*":
		return left * right
	case "/":
		return left / right
	}

	return 0
}

func main() {
	expression := "1 + 2"
	fmt.Println(expression)
	tokens := tokenize(expression)
	fmt.Println(tokens)
	ast := parse(tokens)
	fmt.Printf("%+v\n", ast)
	result := evaluate(ast)
	fmt.Printf("%s = %d\n", expression, result)

}

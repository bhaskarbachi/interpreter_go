package repl

import (
	"bufio"
	"fmt"
	"io"

	"github.com/bhaskarbachi/interpreter_go/token"

	"github.com/bhaskarbachi/interpreter_go/lexer"
)

const PROMPT = ">>"

func Start(in io.Reader, out io.Writer) {

	scanner := bufio.NewScanner(in)

	fmt.Printf(PROMPT)

	for scanner.Scan() {

		code := scanner.Text()
		l := lexer.New(code)

		for tok := l.NextToken(); tok.Type != token.EOF; tok = l.NextToken() {
			fmt.Printf("%+v\n", tok)
		}
		fmt.Printf(PROMPT)
	}

	if err := scanner.Err(); err != nil {
		fmt.Println(err)
	}
}

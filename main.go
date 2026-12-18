package main

import (
	"fmt"
	"os"
)

type code struct {
	COMAND string
	VALUE  any
}

var stack []any
var cd []code

func parser(file_name string) {
	data, err := os.ReadFile(file_name)
	if err != nil {
		fmt.Println("ERROR")
		return
	}

	dt := Lexer_78E(string(data))
	for i := 0; i < len(dt); i++ {
		switch dt[i].COM {
		case "PUSH":
			stack = append(stack, dt[i].VALUE)
		default:
			continue
		}
	}
	for i := 0; i < len(dt); i++ {
		switch dt[i].COM {
		case "PRINT":
			cd = append(cd, code{COMAND: "PRINT", VALUE: dt[i].VALUE})
		default:
			continue
		}
	}
	run(stack, cd)
}

func main() {
	if len(os.Args) == 2 && os.Args[1] == "version" {
		fmt.Println("78E - 0.00.0\nALPHA BUILD [DEV]")
	} else if len(os.Args) == 3 && os.Args[1] == "-r" {
		parser(os.Args[2])
	}
}

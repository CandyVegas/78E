package main

import "fmt"

var idb int
var id int = 0

func run(s []any, c []code) {
	idb = len(s) - 1

	for i := 0; i < len(c); i++ {
		switch c[i].COMAND {
		case "PRINT":
			if c[i].VALUE == "stack" {
				var printed_txt = s[id]
				switch printed_txt {
				case "~s":
					fmt.Print(" ")
				case "~n":
					fmt.Print("\n")
				default:
					fmt.Print(printed_txt)
				}
				id++
			} else if c[i].VALUE == "stack_back" {
				var printed_txt = s[idb]
				switch printed_txt {
				case "~s":
					fmt.Print(" ")
				case "~n":
					fmt.Print("\n")
				default:
					fmt.Print(printed_txt)
				}
				id--
			} else {
				fmt.Print(c[i].VALUE)
			}
		}
	}
}

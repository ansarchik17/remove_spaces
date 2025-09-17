package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println(NoSpace("8 j 8   mBliB8g  imjB8B8  jl  B"))
	fmt.Println(NoSpace("8 8 Bi fk8h B 8 BB8B B B  B888 c hl8 BhB fd"))
	fmt.Println(NoSpace("8aaaaa dddd r     "))
}

func NoSpace(word string) string {
	return strings.ReplaceAll(word, " ", "")
}

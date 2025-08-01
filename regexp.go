package main

import (
	"fmt"
	"regexp"
)

func main() {
	var regex *regexp.Regexp = regexp.MustCompile(`e([a-z])o`)

	fmt.Println(regex.MatchString("eho"))
	fmt.Println(regex.MatchString("edo"))

	fmt.Println(regex.FindAllString("eho edo ejo avo eFo",10))
}
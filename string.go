package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println(strings.Contains("Fulan Valen","Valen"))
	fmt.Println(strings.Split("Fulan Valen"," "))
	fmt.Println(strings.ToLower("Fulan Valen"))
	fmt.Println(strings.ToUpper("Fulan Valen"))
	fmt.Println(strings.Trim("     Fulan Valen  "," "))
	fmt.Println(strings.ReplaceAll("Fulan Valen Fulan Dia","Fulan","Sifulan"))
}
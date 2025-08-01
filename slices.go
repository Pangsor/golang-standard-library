package main

import (
	"fmt"
	"slices"
)

func main() {
	names := []string{"Septiyana", "Pangsor", "Fatimah", "Syakir", "Haidar"}
	values := []int{100, 90, 89, 120}

	fmt.Println(slices.Min(names))
	fmt.Println(slices.Min(values))
	fmt.Println(slices.Max(names))
	fmt.Println(slices.Max(values))
	fmt.Println(slices.Contains(names,"Fulan"))
	fmt.Println(slices.Index(names,"Fulan"))
	fmt.Println(slices.Index(names,"Pangsor"))
}
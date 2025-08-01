package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"strings"
)

func main() {
	csvString := "Septiyana,Pangsor,Fulan\n" +
		"Moro,Bakso,Enak\n" +
		"Haidar,Syakir,Fatimah"

	reader := csv.NewReader(strings.NewReader(csvString))

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}

		fmt.Println(record)
	}
}
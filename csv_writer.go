package main

import (
	"encoding/csv"
	"os"
)

func main() {
	writer := csv.NewWriter(os.Stdout)

	_= writer.Write([]string{"Septiyana","Pangsor","Fulan"})
	_= writer.Write([]string{"Fatimah","Syakir","Haidar"})
	_= writer.Write([]string{"Bandung","Jawa Barat","Indonesia"})

	writer.Flush()
}
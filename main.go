package main

import (
	"fmt"
	"log"
)

func main() {
	text, err := readLinesFromFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	icao := AirportConverter{parser: ParseICAO(""), re: reICAO}
	iata := AirportConverter{parser: ParseIATA(""), re: reIATA}
	date := TimeConverter{re: reDate, layout: "02 Jan 2006"}
	t12 := TimeConverter{re: reT12, layout: "03:04PM (-07:00)"}
	t24 := TimeConverter{re: reT24, layout: "15:04 (-07:00)"}

	converters := []Converter{icao, iata, date, t12, t24}
	for _, c := range converters {
		text, err = c.Convert(text)
		if err != nil {
			log.Fatal(err)
		}
	}

	fmt.Println(text)
	if err := writeToFile("output.txt", text); err != nil {
		log.Fatal(err)
	}
}
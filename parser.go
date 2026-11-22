package main

import (
	"strings"
	"encoding/csv"
	"fmt"
)

type AirportParser interface {
	ParseAirport(text, code string) (string, error)
}

type ParseIATA string

func (p ParseIATA) ParseAirport(text, code string) (string, error) {
	records, err := csv.NewReader(strings.NewReader(text)).ReadAll()

	if err != nil {
		return "", err
	}
	for _, row := range records {
		if len(row) <= 4 || row[4] != code {continue}
		return row[0], nil
	}
	return "", fmt.Errorf("airport %q not found", code)
}


type ParseICAO string

func (p ParseICAO) ParseAirport(text, code string) (string, error) {
	records, err := csv.NewReader(strings.NewReader(text)).ReadAll()
	if err != nil {
		return "", err
	}
	for _, row := range records {
		if len(row) <= 3 || row[3] != code {continue}
		return row[0], nil
	}
	return "", fmt.Errorf("airport %q not found", code)
}

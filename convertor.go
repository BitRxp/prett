package main

import (
	//"fmt"
	"regexp"
	"strings"
	"time"
)

const inputLayout = "2006-01-02T15:04Z07:00"

var (
	reIATA = regexp.MustCompile(`#([A-Z]{3})\b`)
	reICAO = regexp.MustCompile(`##([A-Z]{4})\b`)
	reDate = regexp.MustCompile(`\bD\(([^)]+)\)`)
	reT12  = regexp.MustCompile(`\bT12\(([^)]+)\)`)
	reT24  = regexp.MustCompile(`\bT24\(([^)]+)\)`)
)

type Converter interface {
	Convert(text string) (string, error)
}

type AirportConverter struct {
	parser AirportParser
	re     *regexp.Regexp
}

func (c AirportConverter) Convert(text string) (string, error) {
	result := text
	data, err := readLinesFromFile("airport-lookup.csv")
	if err != nil {
		return "", err
	}
	for _, m := range c.re.FindAllStringSubmatch(text, -1) {
		name, err := c.parser.ParseAirport(data, m[1])
		if err != nil {
			continue
		}
		result = strings.ReplaceAll(result, m[0], name)
	}
	return result, nil
}

type TimeConverter struct {
	re     *regexp.Regexp
	layout string
}

func (c TimeConverter) Convert(text string) (string, error) {
	result := text
	for _, m := range c.re.FindAllStringSubmatch(text, -1) {
		t, err := time.Parse(inputLayout, m[1])
		if err != nil {
			continue
		}
		result = strings.ReplaceAll(result, m[0], t.Format(c.layout))
	}
	return result, nil
}
package main

import (
	"strings"
)

func CleanInput(text string) []string {
	lowString := strings.ToLower(text)
	result := strings.Fields((lowString))
	return result
}

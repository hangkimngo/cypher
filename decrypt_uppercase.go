package main

import "strings"

func decrypt_uppercase(s string) string {
	runes := []rune(s)
	box := ""

	for _, val := range runes {
		if 'A' <= val && val <= 'Z' {
			box += strings.ToLower(string(val))
		} else if 'a' <= val && val <= 'z' {
			box += strings.ToUpper(string(val))
		}
		} else {
			box += string(val)
		}
	}
	return box
}
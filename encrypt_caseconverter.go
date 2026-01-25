package main

import "strings"

func encrypt_caseconverter(s string) string {
	ch_arr := []rune{}
	for _, ch := range s {
		ch_arr = append(ch_arr, ch)
	}
	encrypted := ""
	for _, char := range ch_arr {
		if char >= 'a' && char <= 'z' {
			encrypted += strings.ToUpper(string(char))
		} else if char >= 'A' && char <= 'Z' {
			encrypted += strings.ToLower(string(char))
		} else {
			encrypted += string(char)
		}
	}
	return encrypted
}

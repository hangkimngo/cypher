package main

func encrypt_rot13(s string) string {
	runes := []rune(s)
	box := ""
	for _, val := range runes {
		if 'a' <= val && val <= 'z' {
			box += string('a' + (val-'a'+13)%26)
		} else if 'A' <= val && val <= 'Z' {
			box += string('A' + (val-'A'+13)%26)
		} else {
			box += string(val)
		}
	}
	return box
}


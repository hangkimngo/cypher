package main

func decrypt_reverse(s string) string {

	//1: create a rune array which contains rune of each character
	ch_arr := []rune{}
	for _, ch := range s {
		ch_arr = append(ch_arr, ch)
	}
	decrypted := ""
	for _, char := range ch_arr {
		position := char - 'a'
		shifted := 25 - position
		decrypted += string('a' + shifted)
	}

	return decrypted
}

//func main() {
//	fmt.Println(decrypt_reverse())
//}

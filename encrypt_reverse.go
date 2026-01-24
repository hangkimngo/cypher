package main

func encrypt_reverse(s string) string {
	//1: create a rune array which contains rune of each character
	ch_arr := []rune{}
	for _, ch := range s {
		ch_arr = append(ch_arr, ch)
	}
	encrypted := ""
	for _, char := range ch_arr {
		position := char - 'a'
		shifted := 25 - position
		encrypted += string('a' + shifted)
	}

	return encrypted
}

//func main() {
//	fmt.Println(encrypt_reverse("afd"))
//}

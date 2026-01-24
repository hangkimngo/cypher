package main

import "fmt"

func main() {
	toEncrypt, encoding, message := getInput()
	if toEncrypt == true {
		switch encoding {
		case "Reverse":
			fmt.Println("\nEncrypted message using reverse:")
			fmt.Println(encrypt_reverse(message))
		}
	} else if toEncrypt == false {
		switch encoding {
		case "Reverse":
			fmt.Println("\nDecrypted message using reverse:")
			fmt.Println(decrypt_reverse(message))
		}
	}

}

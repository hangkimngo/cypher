package main

import "fmt"

func main() {
	toEncrypt, encoding, message := getInput()
	if toEncrypt == true {
		switch encoding {
		case "Reverse":
			fmt.Println("\nEncrypted message using reverse:")
			fmt.Println(encrypt_reverse(message))
		case "ROT13":
			fmt.Println("\nEncrypted message using ROT13:")
			fmt.Println(encrypt_rot13(message))
		case "Case Converter":
			fmt.Println("\nEncrypted message using case converter:")
			fmt.Println(encrypt_caseconverter(message))
		}
	} else if toEncrypt == false {
		switch encoding {
		case "Reverse":
			fmt.Println("\nDecrypted message using reverse:")
			fmt.Println(decrypt_reverse(message))
		case "ROT13":
			fmt.Println("\nDecrypted message using ROT13:")
			fmt.Println(decrypt_rot13(message))
		case "Case Converter":
			fmt.Println("\nDecrypted message using case converter:")
			fmt.Println(decrypt_uppercase(message))
		}
	}

}

package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func getInput() (toEncrypt bool, encoding string, message string) {
	var input1 string
	var input2 string
	var input3 string
	fmt.Println("Welcome to the Cypher Tool!")
	// Initiate a scanner
	scanner := bufio.NewScanner(os.Stdin)
	//fmt.Println("\nSelect operation (1/2):\n1. Encrypt.\n2. Decrypt.")
	//Step1: Encrypt or Decrypt. Make the scanner read input from your keyboard and validate the input
	for {
		fmt.Println("\nSelect operation (1/2):\n1. Encrypt.\n2. Decrypt.")
		scanner.Scan()
		input1 = scanner.Text()
		input1 = strings.TrimSpace(input1)
		if input1 != "" {
			if input1 == "1" {
				toEncrypt = true
				break
			} else if input1 == "2" {
				toEncrypt = false
				break
			}
		} else if input1 == "" {
			fmt.Println("Empty input. Please try again.")
			continue
		}
		fmt.Println("Invalid input. Please try again.")
		continue
	}

	//Step2: Encryption type
	for {
		fmt.Println("\nSelect cypher (1/2):\n1. ROT13.\n2. Reverse.\n3. Case Converter.")
		scanner.Scan()
		input2 = scanner.Text()
		input2 = strings.TrimSpace(input2)
		if input2 != "" {
			if input2 == "1" {
				encoding = "ROT13"
				break
			} else if input2 == "2" {
				encoding = "Reverse"
				break
			} else if input2 == "3" {
				encoding = "Case Converter"
				break
			}
		} else if input2 == "" {
			fmt.Println("Empty input. Please try again.")
			continue
		}

		fmt.Println("Invalid input. Please try again.")
		continue
	}

	//Step3: Message input
	for {
		fmt.Println("\nEnter the message:")
		scanner.Scan()
		input3 = scanner.Text()
		input3 = strings.TrimSpace(input3)
		if input3 != "" {

			for _, char := range input3 {
				if (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') {
					message = input3
					break
				} else {
					continue
				}
			}

		} else if input3 == "" {
			fmt.Println("Empty input. Please try again.")
			continue
		}

		if message != "" {
			break
		}
		fmt.Println("Invalid input. Please try again with different message containing alphabet letters.")
		continue
	}
	return toEncrypt, encoding, message
}

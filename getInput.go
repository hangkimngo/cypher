package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func getInput() (toEncrypt bool, encoding string, message string) {

	fmt.Println("Welcome to the Cypher Tool!")
	// Initiate user input reader
	reader := bufio.NewReader(os.Stdin)
	//Step1
	fmt.Println("\nSelect operation (1/2):\n1. Encrypt.\n2. Decrypt.")
	input1, _ := reader.ReadString('\n')
	input1 = strings.TrimSpace(input1)
	number1, _ := strconv.Atoi(input1)
	for number1 != 1 && number1 != 2 {
		fmt.Println("\nSelect operation (1/2):\n1. Encrypt.\n2. Decrypt.")
		input1, _ = reader.ReadString('\n')
		input1 = strings.TrimSpace(input1)
		number1, _ = strconv.Atoi(input1)
	}

	if number1 == 1 {
		toEncrypt = true
	} else {
		toEncrypt = false
	}
	//Step2
	fmt.Println("\nSelect cypher (1/2):\n1. ROT13.\n2. Reverse.\n3. Uppercase.")
	input2, _ := reader.ReadString('\n')
	input2 = strings.TrimSpace(input2)
	number2, _ := strconv.Atoi(input2)
	for number2 != 1 && number2 != 2 && number2 != 3 {
		fmt.Println("\nSelect cypher (1/2):\n1. ROT13.\n2. Reverse.\n3. Case Converter.")
		input2, _ = reader.ReadString('\n')
		input2 = strings.TrimSpace(input2)
		number2, _ = strconv.Atoi(input2)
	}
	if number2 == 1 {
		encoding = "ROT13"
	} else if number2 == 2 {
		encoding = "Reverse"
	} else if number2 == 3 {
		encoding = "Case Converter"
	}
	//Step3
	fmt.Println("\nEnter the message:")
	input3, _ := reader.ReadString('\n')
	message = strings.TrimSpace(input3)

	return toEncrypt, encoding, message
}

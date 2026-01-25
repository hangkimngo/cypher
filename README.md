# Cypher Tools

### Tool provides the user to: 

1. ROT13
    * Encrypts the input using the ROT13 technique, which shifts each letter 13 places forward in the alphabet.
    * Decrypts the input by shifting the letters another 13 places forward to restore their original position.
2. Reverse alphabet
    * Encrypts the input by swapping each letter with its corresponding letter from the opposite end of the alphabet (e.g., A becomes Z).
    * Decrypts the input by reversing the process to return the letters to their original state.
3. Case Converter
    * Converts lowercase letters to uppercase and uppercase letters to lowercase. 
    * Reverses the conversion, changing uppercase back to lowercase and vice versa.

All the symbols stay the way they are.

## The Usage Of The Tools

### ROT13

This tool converts text by shifting every letter 13 places forward in the alphabet.

#### Example usage for Encrypting the input by using ROT13

|     Input     |     Output    |
| ------------- | ------------- |
| Example text! | Rknzcyr grkg! |

#### Example usage for Deccrypting the input by using ROT13

|     Input     |     Output    |
| ------------- | ------------- |
| Rknzcyr grkg! | Example text! |

### Reverse Alphabet

This tool converts each letter into its counterpart from the opposite end of the alphabet (e.g., A becomes Z, and B becomes Y).

#### Example usage for Encrypting the input by using Reverse Alphabet

|     Input     |     Output    |
| ------------- | ------------- |
| Example text! | Vcznkov gvcg! |

#### Example usage for Decrypting the input by using Reverse Alphabet

|     Input     |     Output    |
| ------------- | ------------- |
| Vcznkov gvcg! | Example text! |

### Case Converter

This tool toggles the capitalization of the text, converting all lowercase letters to uppercase and vice versa.

#### Example usage for Encrypting the input by using Case Converter

|     Input     |     Output    |
| ------------- | ------------- |
| Example text! | eXAMPLE TEXT! |

#### Example usage for Decrypting the input by using Case Converter

|     Input     |     Output    |
| ------------- | ------------- |
| eXAMPLE TEXT! | Example text! |


## The Cyphers Used

###### In this project there were used 3 different types of cyphers, which were:

1. ROT13
2. Reverse
3. Case Converter

### ROT13

ROT13 splits alphabet into two 13 + 13 = 26, which can be represented as two lines:

| A | B | C | D | E | F | G | H | I | J | K | L | M |
| - | - | - | - | - | - | - | - | - | - | - | - | - |
| ↕ | ↕ | ↕ | ↕ | ↕ | ↕ | ↕ | ↕ | ↕ | ↕ | ↕ | ↕ | ↕ |
| N | O | P | Q | R | S | T | U | V | W | X | Y | Z |

In ROT13 each of the letter has their on representative on the otherside for example letter A switches to N and U switches to H.

The function itself reads a string that is given by the user, which will be converted into runes array. Each digit will be validated one by one in a range loop. Letters will be converted into their representative from the other side and symbols stay the same. Both encryption and decryption code work pretty much the same. 

###### ROT13 function:

```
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
```

### Reverse

In reverse alphabet the whole alphabet is reversed in encryption and decryption:

> A, B, C, D, E, F, G, H, I, J, K, L, M, N, O, P, Q, R, S, T, U, V, W, Z

> Z, W, V, U, T, S, R, Q, P, O, N, M, L, K, J, I, H, G, F, E, D, C, B, A

So each of the letter represents the opposite side of the alphabet like A switches to Z and U switches to D.

The function itself reads a string that is given by the user, which will be converted into runes array. Each digit will be validated one by one in a range loop. Letters will be converted into their representative from the otherside of the alphabet and symbols stay the same. Both encryption and decryption code work pretty much the same. 

###### Reverse function:

```
func encrypt_reverse(s string) string {

	//1: create a rune array which contains rune of each character
	ch_arr := []rune{}
	for _, ch := range s {
		ch_arr = append(ch_arr, ch)
	}
	encrypted := ""
	for _, char := range ch_arr {
		if char >= 'a' && char <= 'z' {
			position := char - 'a'
			shifted := 25 - position
			encrypted += string('a' + shifted)
		} else if char >= 'A' && char <= 'z' {
			position := char - 'A'
			shifted := 25 - position
			encrypted += string('A' + shifted)
		} else {
			encrypted += string(char)
		}
	}

	return encrypted
}
```

### Case Converter

Case converter encrypts and decrypts the code from lowercase to uppercase and from uppercase to lowercase. 

> A, B, C, D, E, F, G, H, I, J, K, L, M, N, O, P, Q, R, S, T, U, V, W, Z

> a, b, c, d, e, f, g, h, i, j, k, l, m, n, o, p, q, r, s, t, u, v, w, z

The function itself uses one library:

* strings

The function itself reads a string that is given by the user, which will be converted into runes array. Each digit will be validated one by one in a range loop. The functions .ToUpper and .ToLower used from the library "strings" converts the letters to either uppercases or lowercases. All the symbols stay the same.

###### Case converter function:

```
import "strings"

func encrypt_uppercase(s string) string {
	ch_arr := []rune{}
	for _, ch := range s {
		ch_arr = append(ch_arr, ch)
	}
	encrypted := ""
	for _, char := range ch_arr {
		if char >= 'a' && char <= 'z' {
			encrypted += strings.ToUpper(string(char))
		} else {
			encrypted += string(char)
		}
	}
	return encrypted
}
```
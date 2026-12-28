package fn

// Caesar rotates every ASCII letter of s by shift places in the alphabet,
// wrapping from z to a and from Z to A, and keeps its case. A negative shift
// rotates backwards. Any int is a valid shift: only its remainder modulo 26
// matters.
//
// Everything else is kept unchanged, byte for byte: digits, white space,
// punctuation, control characters, non-ASCII characters and invalid UTF-8.
func Caesar(s string, shift int) string {
	// Reduced first, so that adding it to a letter cannot overflow.
	shift %= 26
	if shift < 0 {
		shift += 26
	}
	k := byte(shift)

	// Every byte of a multi-byte UTF-8 character is outside ASCII, so working
	// byte by byte cannot change one.
	b := []byte(s)
	for i, c := range b {
		switch {
		case 'a' <= c && c <= 'z':
			b[i] = 'a' + (c-'a'+k)%26
		case 'A' <= c && c <= 'Z':
			b[i] = 'A' + (c-'A'+k)%26
		}
	}
	return string(b)
}

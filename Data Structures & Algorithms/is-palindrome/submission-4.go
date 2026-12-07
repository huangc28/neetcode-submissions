/*
Was it a car or a cat I saw?
i                          j

1. convert s to lowercase 
2. check s[i] & s[j] are alph-anumeric, if not move the cursor right / left
3. if s[i] != s[j], return false
4. terminate until i == j

ab
ij
*/
func isPalindrome(s string) bool {
	if len(s) == 0 {
		return true
	}	
	s = strings.ToLower(s)

	i, j := 0, len(s)-1
	for i < j {
		if !isAlphaNumeric(s[i]) {
			i++
			continue
		}

		if !isAlphaNumeric(s[j]) {
			j--
			continue
		}

		if s[i] != s[j] {
			return false
		}

		i++
		j--
	}

	return true
}

func isAlphaNumeric(b byte) bool {
	if b >= 'a' && b <= 'z' {
		return true
	}

	if b >= 'A' && b <= 'Z' {
		return true
	}

	if b >= '0' && b <= '9' {
		return true
	}

	return false
}

func minWindow(s string, t string) string {
	if len(t) == 0 || len(s) < len(t) {
		return ""
	}

	needCount := make(map[byte]int)
	for i := 0; i < len(t); i++ {
		needCount[t[i]]++
	}

	haveCount := make(map[byte]int)

	res := ""
	have, need := 0, len(needCount) // distinct chars satisfied vs distinct chars needed

	l := 0
	for r := 0; r < len(s); r++ {
		c := s[r]
		haveCount[c]++

		// Only count toward "have" if c is needed and we just met its required freq
		if needCount[c] > 0 && haveCount[c] == needCount[c] {
			have++
		}

		// If window is valid, shrink from left
		for have == need {
			// Update best answer
			if res == "" || (r-l+1) < len(res) {
				res = s[l : r+1]
			}

			left := s[l]
			haveCount[left]--

			// If left is needed and we dropped below requirement, window becomes invalid
			if needCount[left] > 0 && haveCount[left] < needCount[left] {
				have--
			}
			l++
		}
	}

	return res
}
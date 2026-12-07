func groupAnagrams(strs []string) [][]string {
    if len(strs) == 0 {
        return [][]string{}
    }

	// Map to record string in utf8-'a' and string position in strs[]
	m := make(map[[26]int][]string)

	// Compose the anagram < -- > position map
	for _, str := range strs {
		charCounts := [26]int{}
		for i := 0; i < len(str); i++ {
			charCounts[str[i]-'a'] += 1
		}
		m[charCounts] = append(m[charCounts], str)
	}

	// Gather the result from anagram position map
	res := make([][]string, 0, len(m))
	for _, anagramGroup := range m {
		res = append(res, anagramGroup)
	}
	return res

}

/*
	{
		[0:1,2:1,12:1]: [act, hat, cats],
		[10,11,13]: [pots,tops],

	}
*/
func groupAnagrams(strs []string) [][]string {
	// Key is 26 slices of chars cnt.
	cntmap := make(map[[26]int][]string)

	// Iterate through `strs` and count char in each string. Store the count slice in res map.
	for _, str := range strs {
		cnts := [26]int{}	
		for i := 0; i < len(str); i++ {
			cnts[str[i]-'a']++
		}
		cntmap[cnts] = append(cntmap[cnts], str)
	}

	res := [][]string{}	
	for _, group := range cntmap {
		res = append(res, group)
	}

	return res
}

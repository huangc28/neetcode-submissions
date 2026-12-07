/*
encode:
5#Hello5#World
  2
decode:
5#Hello5#World
        i       

[7, 8) -> 5
[9,14] -> World

res = [Hello, ]

The range from `i` to `#` (exclusive) of the string sector is always the number of chars in the current string sector being decoded 
`5` strconv 5 so the length of string is 5, so we know the actual string is ranging from `index@#` to `index@#+5+1`. Append `Hello`
to []string. move i to `index@#+5+1` in this case `7`

We repeat the above procedure again until we hit end of string

*/
type Solution struct{}

func (s *Solution) Encode(strs []string) string {
	// Hello
	// World
	// 5#Hello -> 1st iter
	// 5#Hello5#World
	// res := ""
	// for _, str := range strs {
	// 	res += fmt.Sprintf("%d#%s", len(str), str)
	// }
	// return res
	// 以上這種寫法 res += 會一直 copy 原先的 string value 然後 append 新的, 效能上會不好

	var builder strings.Builder
	for _, str := range strs {
		builder.WriteString(strconv.Itoa(len(str)))	
		builder.WriteString("#")
		builder.WriteString(str)
	}
	return builder.String()
}

func (s *Solution) Decode(encoded string) []string {
	res := []string{} // [Hello]
	i := 0
	for i < len(encoded) {
		// We need to identify the pos of `#`
		// 5#Hello5#World
		//        i
		//          d
		//                
		delimpos := strings.Index(encoded[i:], "#")
		slen := encoded[i:i+delimpos] // exclude delimpos, 5
		slendig, _ := strconv.Atoi(slen) // convert len to int
		segstr := encoded[i+delimpos+1:i+delimpos+1+slendig] // exclude the first char of next string segment to decode
		
		// append str to res
		res = append(res, segstr)

		// move i to next string segment to decode
		i = i + delimpos + 1 + slendig
	}
	return res
}

type Solution struct{}

func (s *Solution) Encode(strs []string) string {
    var encstr string
    for _, str := range strs {
        encstr += fmt.Sprintf("%d#%s", len(str), str)
    }
    return encstr
}

func (s *Solution) Decode(encoded string) []string {
    i := 0
    res := make([]string, 0)
    for i < len(encoded) {
        splitIdx := strings.Index(encoded[i:], "#")
        l, _ := strconv.Atoi(encoded[i:i+splitIdx])
        
        start := i+splitIdx+1
        end := i+splitIdx+1+l
        s := encoded[start:end]
        res = append(res, s)
        
        i = end
    }
    return res
}

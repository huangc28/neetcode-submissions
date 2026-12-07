type Trie struct {
	dict map[byte]*Trie
	word string
}

func (t *Trie) InsertWord(word string) {
	curr := t
	for i := 0; i < len(word); i++ {
		ch := word[i]
		if curr.dict[ch] == nil {
			curr.dict[ch] = &Trie{
				dict: make(map[byte]*Trie),
			}
		}
		curr = curr.dict[ch]
	}
	curr.word = word
}

var dirs [][]int = [][]int{
	{-1, 0}, // up
	{0, 1}, // right
	{1, 0}, // down
	{0, -1}, // left
}

func findWords(board [][]byte, words []string) []string {
	// Initialize trie.
	trie := &Trie{ dict: make(map[byte]*Trie) }

	// Add word to trie.
	for _, word := range words {
		trie.InsertWord(word)
	}

	// Init visited map
	visited := make([][]bool, len(board))
	for y := 0; y < len(board); y++ {
		visited[y] = make([]bool, len(board[y]))
	}

	// Init result words
	res := make([]string, 0)
	var dfs func(y, x int, trie *Trie)
	dfs = func(y, x int, trie *Trie) {
		// check:	
		//.  - y, x out of bound
		//.  - visited
		//   - char exists in trie
		if y < 0 || y > len(board)-1 || x < 0 || x > len(board[y]) - 1 || visited[y][x] {
			return
		}

		ch := board[y][x]
		if trie.dict[ch] == nil {
			return 
		}

		// char exists in trie. Is it a word?
		if trie.dict[ch].word != "" {
			res = append(res, trie.dict[ch].word)
			trie.dict[ch].word = ""
		}

		// mark current position as visited
		visited[y][x] = true

		for _, dir := range dirs {
			dfs(y+dir[0], x+dir[1], trie.dict[ch])
		}

		// unmark current position as visited
		visited[y][x] = false
	}

	for y := 0; y < len(board); y++ {
		for x := 0; x < len(board[y]); x++ {
			dfs(y, x, trie)
		}
	}

	return res
}

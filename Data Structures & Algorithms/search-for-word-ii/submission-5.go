/*
Compose a trie based on slice of words.

1. Traverse each grid and perform `dfs` search
2. If char at position (y, x) doesn't match what's currently at in Trie, return 
   dfs recursive function
3. If char at position (y, x) matches what's currently at in Trie
	 - If it's word, append to result and reset `trie.word = ""` so we don't 
	   append same word in result
	 - mark current position as visited so we don't visit the same grid 
	   and perform dfs search on next grid.
*/

type Trie struct {
	dict map[byte]*Trie
	word string
}

func (this *Trie) InsertWord(word string) {
	curr := this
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
	root := &Trie{ 
		dict: make(map[byte]*Trie),
	}
	
	// Insert words to trie. 
	for i := 0; i < len(words); i++ {
		word := words[i]
		root.InsertWord(word)
	}

	// Init visited map.
	visited := make([][]bool, len(board))
	for y := 0; y < len(board); y++ {
		visited[y] = make([]bool, len(board[y]))
	}

	res := make([]string, 0)
	var dfs func(y, x int, trie *Trie)
	dfs = func(y, x int, trie *Trie) {
		// If coordinate is out of bound, return recursion
		if y < 0 || y > len(board)-1 || x < 0 || x > len(board[y])-1 || visited[y][x] {
			return
		}

		// char at current coordinate does not exist.
		ch := board[y][x]
		if trie.dict[ch] == nil {
			return
		}

		// char at current coordinate does exist.
		if trie.dict[ch].word != "" {
			res = append(res, trie.dict[ch].word)
			trie.dict[ch].word = "" // Don't add the same word to result if we found it in the follow up grids
		}

		visited[y][x] = true
		for _, dir := range dirs {
			dfs(y+dir[0], x+dir[1], trie.dict[ch])
		}
		visited[y][x] = false
	}

	for y := 0; y < len(board); y++ {
		for x := 0; x < len(board[y]); x++ {
			dfs(y, x, root)
		}
	}

	return res
}
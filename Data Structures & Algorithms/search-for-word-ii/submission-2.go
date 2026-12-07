/*
Let store words in a Trie data structure. Iterate through every grid on the board 
and start doing `depth first search` to find matching word in the list.

Once we found a matching word in trie, we reset word by `trie.Word = ""` 因為從不同 grid 找都有可能找到同個單字。
這樣的話，此單字會被重複加 2 次到 ans。為了避免這種情況，我們要 reset `trie.Word=""`

root
  \
   b
    \
     a
	  |
	  t
	   \
	   bat
*/
type Trie struct {
	root map[byte]*Trie
	isWord string
}

func (trie *Trie) InsertWord(word string) {
	curr := trie
	for i := 0; i < len(word); i++ {
		if curr.root[word[i]] == nil {
			curr.root[word[i]] = &Trie{ root: make(map[byte]*Trie) } 
		} 
		curr = curr.root[word[i]]
	}
	curr.isWord = word
}

// The direction that we can move.
var dirs [][]int = [][]int{
	{-1, 0}, // up
	{0, 1}, // right
	{1, 0}, // down
	{0, -1}, // left
}

/*
  root
   /
  a
*/

func findWords(board [][]byte, words []string) []string {
	// Initialize a trie
	trie := &Trie{ root: make(map[byte]*Trie) }

	// Start inserting words
	for _, word := range words {
		trie.InsertWord(word)
	}

	// Record visited coordination, since is a 2 dimension board,
	// we can use 2d array.
	visited := make([][]bool, len(board))
	for i := range board {
		visited[i] = make([]bool, len(board[i]))
	}

	// Prepare dfs function and res 
	res := make([]string, 0)	
	var dfs func(y, x int, trie *Trie)
	dfs = func(y, x int, trie *Trie) {
		// If the coordinate is out of bound or char doesn't exists in trie,
		// simply return
		if y < 0 || y > len(board) - 1 || x < 0 || x > len(board[y]) - 1 || visited[y][x] {
			return 
		}

		char := board[y][x]
		if trie.root[char] == nil {
			return
		}


		// Char exists, let's check if it's a word,
		// append it to result and reset isWord to empty string
		// to prevent dfs search from other grid to found duplicate word.
		if trie.root[char].isWord != "" {
			res = append(res, trie.root[char].isWord)	
			trie.root[char].isWord = ""
		}

		visited[y][x] = true

		// If char at (y,x) exists in trie but is not a word, we continue search
		// all direction from current position to find potential word
		for _, dir := range dirs {
			dfs(y+dir[0], x+dir[1], trie.root[char])
		}

		visited[y][x] = false
	}
	
	for y := 0; y < len(board); y++ {
		for x := 0; x < len(board[y]); x++ {
			dfs(y, x, trie)
		}
	}

	return res
}

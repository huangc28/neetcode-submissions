/*
1. Create a trie, insert all words to this trie
2. Iterate through this board for each coordinate. Pass coordinate and trie as argument
   to depth first search recursive function `dfs`.
3. For each grid we visit `up`, `right`, `down`, `left`  and record
   current position in `visited` map so we don't revisit this grid.
4. If trie.word != "", that means the current position can form a word.
   we push the word to `res` and empty the `word` on that level of trie node
   to prevent the same word being addes to `res`


  root
  / 
 b   
 | 
 a 
 | \ 
 t  c
 |   \
 *    k
      |
      *
res= 
*/

type Trie struct {
	charMap map[byte]*Trie
	word string
}

func (t *Trie) Insert(word string) {
	curr := t
	for i := 0; i < len(word); i++ {
		char := word[i]
		if _, exists := curr.charMap[char]; !exists {
			curr.charMap[char] = &Trie{
				charMap: make(map[byte]*Trie), 
			}
		}	
		curr = curr.charMap[char]
	}
	curr.word = word	
}

var dirs = [][]int{
	{-1, 0},
	{0, 1},
	{1, 0},
	{0, -1},
}

func findWords(board [][]byte, words []string) []string {
	trie := &Trie{
		charMap: make(map[byte]*Trie),	
	}
	// Add words to trie.
	for _, word := range words {
		trie.Insert(word)	
	}

	// Create visited map so we don't reenter to 
	// previous position.
	visited := make([][]bool, len(board))
	for y := 0; y < len(board); y++ {
		visited[y] = make([]bool, len(board[y]))	
	}

	// slice to store result words
	res := make([]string, 0 , len(words))

	// depth first search recursive function
	var dfs func(y, x int, trie *Trie) 
	dfs = func(y, x int, trie *Trie) {
		// Check if it's out of bound and 
		// if it's visited. if out of bound or
		// it's visited, return
		if y < 0 || y > len(board)-1 || x < 0 || x > len(board[y]) -1 || visited[y][x] {
			return
		}

		char := board[y][x]

		// Check if char at (y,x) exists in trie
		// If not, return
		if _, exists := trie.charMap[char]; !exists {
			return
		}

		// Check if char in trie is word.
		// If is word, added to `res` array
		// and reset `word`
		if trie.charMap[char].word != "" {
			res = append(res, trie.charMap[char].word)	
			trie.charMap[char].word = ""
		}

		// Mark current position as visited
		visited[y][x] = true

		// Iterate through 4 directions  	
		// recursively
		for _, dir := range dirs {
			dfs(y+dir[0], x+dir[1], trie.charMap[char])	
		}

		// Unmark current position as visited.
		visited[y][x] = false
	}

	for y := 0; y < len(board); y++ {
		for x := 0; x < len(board[y]); x++ {
			dfs(y, x, trie)
		}
	}

	return res
}

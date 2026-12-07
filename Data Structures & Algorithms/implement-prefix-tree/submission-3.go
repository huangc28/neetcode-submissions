/*
	 root
     / 
	d
	|
	o
	|
	g
*/

type TrieNode struct {
	trie map[byte]*TrieNode
	isWord bool
}

type PrefixTree struct {
	root *TrieNode
}

func Constructor() PrefixTree {
	return PrefixTree{
		root: &TrieNode{ trie: make(map[byte]*TrieNode) },
	}
}

func (this *PrefixTree) Insert(word string) {
	curr := this.root // assign root trie pointer
	for i := 0; i < len(word); i++ {
		char := word[i]	
		if curr.trie[char] == nil {
			curr.trie[char] = &TrieNode{ trie: make(map[byte]*TrieNode) }
		}
		curr = curr.trie[char]
	}
	curr.isWord = true
}

func (this *PrefixTree) Search(word string) bool {
	curr := this.root
	for i := 0; i < len(word); i++ { // Iterate through every char in word
		char := word[i]
		if curr.trie[char] == nil { // If curr.trie[char] not exists, word isn't in the trie
			return false
		}	
		curr = curr.trie[char]
	}
	return curr.isWord
}

func (this *PrefixTree) StartsWith(prefix string) bool {
	curr := this.root
	for i := 0; i < len(prefix); i++ { // Iterate through every char in word
		char := prefix[i]
		if curr.trie[char] == nil { // If curr.trie[char] not exists, word isn't in the trie
			return false
		}	
		curr = curr.trie[char]
	}
	return true
}

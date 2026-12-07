/*
    d b     m
   /   \     \
  a     a     a
 /       \     \
 y        y     y

 if encounter `.` meaning that we accept all character. 
 for loop each char, recursively 
*/

type TrieNode struct {
	children map[rune]*TrieNode
	isEnd bool
}

type WordDictionary struct {
	root *TrieNode	
}

func Constructor() WordDictionary {
	return WordDictionary{
		root:  &TrieNode{
			children: make(map[rune]*TrieNode),
		},
	}
}

func (this *WordDictionary) AddWord(word string)  {
	curr := this.root
	for _, ch := range word {
		if curr.children[ch] == nil {
			curr.children[ch] = &TrieNode{
				children: make(map[rune]*TrieNode),
			}	
		}
		curr = curr.children[ch]
	}
	curr.isEnd = true	
}

func (this *WordDictionary) Search(word string) bool {
	var dfs func(idx int, root *TrieNode) bool
	dfs = func(idx int, root *TrieNode) bool {
		curr := root
		for i := idx; i < len(word); i++ {
			ch := rune(word[i])
			if ch == '.' {
				for _, child := range curr.children {
					if dfs(i+1, child) {
						return true
					}
				}
				return false
			} else {
				if curr.children[ch] == nil {
					return false
				}
				curr = curr.children[ch]
			}
		}
		return curr.isEnd
	}

	return dfs(0, this.root)
}

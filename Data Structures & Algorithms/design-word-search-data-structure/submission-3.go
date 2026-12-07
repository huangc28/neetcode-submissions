/*
*/

type Trie struct {
	dict map[byte]*Trie
	isWord bool
}

type WordDictionary struct {
	root *Trie
}

func Constructor() WordDictionary {
	return WordDictionary{
		root: &Trie{
			dict: make(map[byte]*Trie),
		},
	}
}

func (this *WordDictionary) AddWord(word string)  {
	curr := this.root 			
	for i := 0; i < len(word); i++ {
		ch := word[i]
		if curr.dict[ch] == nil {
			curr.dict[ch] = &Trie{
				dict: make(map[byte]*Trie),
			}
		}
		curr = curr.dict[ch]
	}
	curr.isWord = true	
}

/*
	.ay
      i


        root
	  /  |  \  
	 d   b   m
    /    |    \
   a     a     a
  /      |      \
 y	     y       y
*/
func (this *WordDictionary) Search(word string) bool {
	var dfs func(idx int, trie *Trie) bool
	dfs = func(idx int, trie *Trie) bool {
		curr := trie
		for i := idx; i < len(word); i++ {
			ch := word[i]
			if ch == '.' {
				for _, trie := range curr.dict {
					if dfs(i+1, trie) {
						return true
					}
				}
				return false
			} else {
				if curr.dict[ch] == nil {
					return false
				}
				curr = curr.dict[ch]
			}
		}
		return curr.isWord
	}

	return dfs(0, this.root)
}

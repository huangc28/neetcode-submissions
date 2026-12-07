/*
	root
	/ | \
   d  b  m
   |  |  |
   a  a  a
   |  |  |
   y  y  y

depth first search
   
*/
type Trie struct {
	charMap map[byte]*Trie	
	isWord bool
}


type WordDictionary struct {
	trie *Trie
}

func Constructor() WordDictionary {
	return WordDictionary{
		trie: &Trie{ charMap: make(map[byte]*Trie) },
	}
}

func (this *WordDictionary) AddWord(word string)  {
	curr := this.trie
	for i := 0; i < len(word); i++ {
		char := word[i]	
		if _, exists := curr.charMap[char]; !exists {
			curr.charMap[char] = &Trie{
				charMap: make(map[byte]*Trie),	
			}
		}
		curr = curr.charMap[char]
	}
	curr.isWord = true
}

func (this *WordDictionary) Search(word string) bool {
	var dfs func(int, *Trie) bool
	dfs = func(j int, trie *Trie) bool {
		for i := j; i < len(word); i++ {
			char := word[i]	
			if char == '.' { // '.'  matches everything, perform depth first search. 
				for _, t := range trie.charMap {
					if dfs(i+1, t) {
						return true
					}						
				}
				return false
			} else {
				if _, exists := trie.charMap[char]; !exists {
					return false	
				}
				trie = trie.charMap[char]
			}
		}
		return trie.isWord
	}

	return dfs(0, this.trie)
}

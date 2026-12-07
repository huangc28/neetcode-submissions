type Trie struct {
	dict map[byte]*Trie
	isWord bool
}

type PrefixTree struct {
	trie *Trie
}

func Constructor() PrefixTree {
	return PrefixTree{
		trie: &Trie{ 
			dict: make(map[byte]*Trie),
		},
	}
}

func (this *PrefixTree) Insert(word string) {
	curr := this.trie	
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
	If byte does't exist in dict, return false.
	If we reaches the leaf of a trie, return isWord
*/
func (this *PrefixTree) Search(word string) bool {
	curr := this.trie		
	for i := 0; i < len(word); i++ {
		ch := word[i]
		if curr.dict[ch] == nil {
			return false
		}
		curr = curr.dict[ch]
	}	
	return curr.isWord
}

func (this *PrefixTree) StartsWith(prefix string) bool {
	curr := this.trie		
	for i := 0; i < len(prefix); i++ {
		ch := prefix[i]
		if curr.dict[ch] == nil {
			return false
		}
		curr = curr.dict[ch]
	}	
	return true
}

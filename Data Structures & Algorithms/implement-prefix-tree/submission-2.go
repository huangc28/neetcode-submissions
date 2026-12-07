/*
	root
	/ 
   d  
   |
   o
   |
   g  
*/

type Trie struct {
	dict map[byte]*Trie
	isWord bool
}

type PrefixTree struct {
	root *Trie
}

func Constructor() PrefixTree {
	return PrefixTree{
		root: &Trie{
			dict: make(map[byte]*Trie),
		},
	}
}

func (this *PrefixTree) Insert(word string) {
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

func (this *PrefixTree) Search(word string) bool {
	curr := this.root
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
	curr := this.root
	for i := 0; i < len(prefix); i++ {
		ch := prefix[i]
		if curr.dict[ch] == nil {
			return false
		}	
		curr = curr.dict[ch]
	}
	return true
}

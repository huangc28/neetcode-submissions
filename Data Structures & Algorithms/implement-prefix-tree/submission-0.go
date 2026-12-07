type Node struct {
	children map[rune]*Node
	isEnd bool
}

type PrefixTree struct {
	root *Node
}

func Constructor() PrefixTree {
	return PrefixTree{ 
		root: &Node{
			children: make(map[rune]*Node),
		}, 
	}
}

func (this *PrefixTree) Insert(word string) {
	curr := this.root
	for _, ch := range word {
		if _, exists := curr.children[ch]; !exists {
			curr.children[ch] = &Node{  
				children: make(map[rune]*Node),
			}
		}
		curr = curr.children[ch]
	}
	curr.isEnd = true
}

func (this *PrefixTree) Search(word string) bool {
	curr := this.root
	for _, ch := range word {
		if _, exists := curr.children[ch]; !exists {
			return false
		}
		curr = curr.children[ch]
	}
	return curr.isEnd
}

func (this *PrefixTree) StartsWith(prefix string) bool {
	curr := this.root
	for _, ch := range prefix {
		if _, exists := curr.children[ch]; !exists {
			return false
		}
		curr = curr.children[ch]
	}
	return true
}

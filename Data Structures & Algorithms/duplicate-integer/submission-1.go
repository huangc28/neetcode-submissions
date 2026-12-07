/*
{
 1: 1
 2: 1
 3: 1
 3: 1
}
*/
func hasDuplicate(nums []int) bool {
	dupmap := map[int]bool{}
	// Iterate through nums, if number doesn't exist in `dupmap` add it
	// to `dupmap`, or else return true.
	for _, v := range nums {
		if _, exists := dupmap[v]; exists {
			return true
		}
		dupmap[v] = true
	}	
	return false	
}

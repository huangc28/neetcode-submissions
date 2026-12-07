/*
{
 1: 1
 2: 1
 3: 1
 3: 1
}

space: O(n)
*/
func hasDuplicate(nums []int) bool {
	seen := map[int]struct{}{}
	for _, num := range nums {
		seen[num] = struct{}{}
	}
	return len(seen) < len(nums)
}

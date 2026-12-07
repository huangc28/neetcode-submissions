/*
Complement method:

{  
  3: 0
}

7-3=4
7-4=3 exists
[0,1]

target=10
{8:0,5:1,}
[2,5,5,11]
     i

*/
func twoSum(nums []int, target int) []int {
	compmap := map[int]int{}
	for p1, num := range nums {
		diff := target-num
		p2, exists := compmap[diff]
		if exists {
			return []int{p2, p1}
		}	
		compmap[num] = p1 
	}
	return []int{}
}

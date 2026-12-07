/*
number=[1,2,3,4], target=3
        i j
1+4=5, 5>3
1+3=4, 4>3
1+2=3, 3==3, res=[0,1]

*/
func twoSum(numbers []int, target int) []int {
	i, j := 0, len(numbers)-1
	for i < j {
		sum := numbers[i] + numbers[j]
		if sum > target {
			j--
		} else if sum < target {
			i++
		} else {
			return []int{i+1,j+1}
		}
	}
	return []int{}
}

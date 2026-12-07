/*
num = [1,2,2,3,3,3], k=2
{
	1: 1
	2: 2
	3: 3
}

[2,3]

The most frequency a number can appear is 6 times which is `length of num`
freq 1: [1]
freq 2: [2]
freq 3: [3]
freq 4: []
freq 5: []
freq 6: []
bucket = [0,0,0,0,0,0,0]
          0,1,2,3,4,5,6

Time: 
*/
func topKFrequent(nums []int, k int) []int {
	// freq, num map. store the num and it's appearence freq in a map
	// num:freq
	freqMap := make(map[int]int) // O(n)
	for i := 0; i < len(nums); i++ {
		freqMap[nums[i]]++	
	}

	// Iterate through freqMap, dump the `num` to frequency bucket
	freqBuckets := make([][]int, len(nums)+1)
	for i := 0; i < len(freqBuckets); i++ {
		freqBuckets[i] = make([]int, 0) 
	}
	for v, freq := range freqMap {
		freqBuckets[freq] = append(freqBuckets[freq], v)
	}

	// Iterate k times to dump the number out from most freq to less freq
	res := []int{}
	for i := len(freqBuckets)-1; i >= 0; i-- { // The nest loops adds up to be O(n) in total time complexity
		bucket := freqBuckets[i]
		for j := 0; j < len(bucket); j++ {
			res = append(res, bucket[j])	
			if k == len(res) {
				return res
			}
		}
	}

	return res
}

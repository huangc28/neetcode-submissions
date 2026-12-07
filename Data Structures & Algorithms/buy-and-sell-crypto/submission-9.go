/*
maxProfit=4
minPrice=1
[10,1,5,6,7,1]
      i
  
*/
func maxProfit(prices []int) int {
	if len(prices) == 0 {
		return 0
	}

	minPrice, maxProfit := math.MaxInt, 0
	for i := 0; i < len(prices); i++ {
		minPrice = min(minPrice, prices[i])
		maxProfit = max(maxProfit, prices[i] - minPrice)
	}
	return maxProfit
}

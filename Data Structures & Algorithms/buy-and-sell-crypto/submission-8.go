/*
maxprofit = 6 
minprice = ~max,10
[10,1,5,6,7,1]
    i           
            j  
*/
func maxProfit(prices []int) int {
	if len(prices) == 0 {
		return 0
	}
	maxProfit, minprice := 0, math.MaxInt 
	for i := 0; i < len(prices)-1; i++ {
		if prices[i] >= minprice { 
			continue
		}	

		for j := i+1; j < len(prices); j++ {
			profit := prices[j] - prices[i]
			maxProfit = max(profit, maxProfit)
		}

		minprice = min(minprice, prices[i])
	}
	
	return maxProfit
}

func max(i, j int) int {
	if i > j {
		return i
	}
	return j
}

func min(i, j int) int {
	if i < j {
		return i
	}
	return j
}

/*
p = [10,1,5,6,7,1]
      i
        j

maxProfit = 6
- p[2] - p[1] = 4
  p[3] - p[1] = 5
  p[4] - p[1] = 6

- p[3] - p[2] = 1  
- p[4] - p[2] = 2  
- p[5] - p[2] = -4 next  
*/
func maxProfit(prices []int) int {
    maxProfit := 0
    for l := 0; l < len(prices)-1; l++ {
        r := l + 1
        if prices[r] <= prices[l] {
            continue    
        }
        
        for r < len(prices) && prices[r] > prices[l] {
            maxProfit = max(maxProfit, prices[r] - prices[l])
            r++
        }
    }
    return maxProfit
}

func max(i, j int) int {
    if i > j {
        return i
    }
    return j
} 

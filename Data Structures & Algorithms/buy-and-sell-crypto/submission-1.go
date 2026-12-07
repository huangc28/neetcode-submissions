/*
prices = [10,1,5,6,7,1]
           j    i                 
buy@0 sell@1 = 1-10=-9
buy@0 sell@1 = 1-10=-9
*/
func maxProfit(prices []int) int {
    if len(prices) == 0 {
        return 0
    }
    minPrice := prices[0]
    res := 0
    for i := 1; i < len(prices); i++ {
        res = max(res, prices[i] - minPrice)
        if prices[i] < minPrice {
            minPrice = prices[i]
        }
    }
    return res
}

func max(i, j int) int {
    if i > j {
        return i
    }
    return j
}

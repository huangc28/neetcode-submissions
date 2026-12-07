/*
prices = [10,1,5,6,7,1]
           j    i                 
buy@0 sell@1 = 1-10=-9
buy@0 sell@1 = 1-10=-9
*/
func maxProfit(prices []int) int {
    res := 0
    for i := 1; i < len(prices); i++ {
        for j := 0; j < i; j++ {
            profit := prices[i] - prices[j]
            if profit <= 0 {
                continue
            }
            res = max(res, profit)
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

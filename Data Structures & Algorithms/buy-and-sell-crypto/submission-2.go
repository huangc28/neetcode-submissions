func maxProfit(prices []int) int {
    profit := 0
    i := 0
    for i < len(prices)-1 {
        j := i + 1 // selling day

        // If the price at current day is higher
        // than the price at next day, I might just buy
        // the stock the next day
        if prices[j] <= prices[i] {
            i = j
            continue
        }

        for j < len(prices) && prices[j] > prices[i] {
            profit = max(profit, prices[j] - prices[i])
            j++
        }
        i = j
    }
    return profit
}

func max(i, j int) int {
    if i > j {
        return i
    }
    return j
}

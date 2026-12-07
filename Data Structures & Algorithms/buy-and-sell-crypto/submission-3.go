/* 
profit = ~4,~5,6
prices = [10,1,5,6,7,1]
                      
- 我買在第 0 天，在第 1 天賣出有賺錢嗎？沒有，move i to j, continue
- 我買在地 1 天，在第 2 天賣出有賺錢嗎？有, move j forward
  賣在第 3 天有賺錢嗎？有，move j forward
  賣在第 4 天有賺錢嗎？有，move j forward
  賣在第 5 天有賺錢嗎？沒有，move i to j, continue
- i > len(prices)-1, break loop


*/
func maxProfit(prices []int) int {
    mp := 0
    i := 0
    for i < len(prices)-1 {
        j := i+1 
        
        // Price at next day is <= prices at current day.
        if prices[j] <= prices[i] {
            i = j
            continue
        }

        // Price at next day is > price at current day,
        // calc the profit between day at j and day at i,
        // and compare it with current max profit. 
        for j < len(prices) && prices[j] > prices[i] {
            mp = max(mp, prices[j] - prices[i])
            j++
        }

        i = j
    }
    return mp
}

func max(i, j int) int {
    if i > j {
        return i
    }
    return j
}

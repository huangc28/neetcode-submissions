/*
p = [10,1,5,6,7,1]
                l 
                r

max=6
p[1] <= p[0]
p[2] > p[1]
p[3] > p[1]
p[4] > p[1]
p[5] <= p[1], l = r


*/
func maxProfit(prices []int) int {
    mp := 0
    for l := 0; l < len(prices)-1; l++ {
        r := l+1 
        if prices[r] <= prices[l] { // selling at next day has not profit
            continue
        } else {
            for r < len(prices) && prices[r] > prices[l] {
                if prices[r] - prices[l] > mp {
                    mp = prices[r] - prices[l]
                }
                r++
            }
            l = r-1
        }
    }

    return mp
}

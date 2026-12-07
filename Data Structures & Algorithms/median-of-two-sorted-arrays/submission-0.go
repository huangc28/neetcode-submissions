/* 

[1,2], [3], median value = 2

 a = [1,3] median value = (3+2)/2 = 2.5
 b = [2,4]
      m
       
 length of (a, b) combined is 4, half is 2
 2-1=1

 aLeftPart = [1], aRightPart = [3]
 bLeftPart = [2], bRightPart = [4]

How do we know we found the correct parition? 

aLeftPart[0] <= bRightPart[0] and
bLeftPart[0] <= aRightPart[0]

this means that we found the correct partition to form the median.
If len(a)+len(b) is odd, the median is going to be:

max(aLeftPart[0], bLeftPart[0])

If len(a)+len(b) id even, the median is going to be:
(max(aLeftPart[0], bLeftPart[0]) + min(aRightPart[0], bRightPart[0])) / 2

*/ 

func findMedianSortedArrays(nums1 []int, nums2 []int) float64 {
 A, B := nums1, nums2
    total := len(A) + len(B)
    half := (total + 1) / 2

    if len(B) < len(A) {
        A, B = B, A
    }

    l, r := 0, len(A)
    for l <= r {
        i := (l + r) / 2
        j := half - i

        Aleft := math.MinInt64
        if i > 0 {
            Aleft = A[i-1]
        }
        Aright := math.MaxInt64
        if i < len(A) {
            Aright = A[i]
        }
        Bleft := math.MinInt64
        if j > 0 {
            Bleft = B[j-1]
        }
        Bright := math.MaxInt64
        if j < len(B) {
            Bright = B[j]
        }

        if Aleft <= Bright && Bleft <= Aright {
            if total%2 != 0 {
                return float64(max(Aleft, Bleft))
            }
            return (float64(max(Aleft, Bleft)) + float64(min(Aright, Bright))) / 2.0
        } else if Aleft > Bright {
            r = i - 1
        } else {
            l = i + 1
        }
    }
    return -1
}

func isOdd(i int) bool {
    if i%2==0 { // even
        return false
    }
    return true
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
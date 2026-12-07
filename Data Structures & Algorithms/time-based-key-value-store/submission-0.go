type Item struct {
    Val string
    Timestamp int
}

type TimeMap struct {
     // Key value store of our items
     kv map[string][]Item   
}

func Constructor() TimeMap {
    return TimeMap{
        kv: make(map[string][]Item),
    }
}

func (this *TimeMap) Set(key string, value string, timestamp int) {
    // If key not exists in kv, create a new slice of Items
    if _, exists := this.kv[key]; !exists {
        this.kv[key] = make([]Item, 0)
    }

    // Append new item to the slice
    this.kv[key] = append(this.kv[key], Item{ value, timestamp })
}

func (this *TimeMap) Get(key string, timestamp int) string {
    // If key does not exist in kv, return empty string
    items, exists := this.kv[key]
    if !exists || len(items) == 0 {
        return ""
    }

    // Perform binary search to find the Item that it's item.timestamp is <= timestamp
    res := ""
    l, r := 0, len(items)-1 
    for l <= r {
        mid := (l+r)/2 // find mid pivot
        // If ref[mid].Timestamp < timestamp, it might be a potential match.
        if items[mid].Timestamp == timestamp {
            return items[mid].Val
        }

        if items[mid].Timestamp < timestamp {
            res = items[mid].Val
            l = mid + 1
        } else {
            r = mid - 1
        }
    }
    return res
}

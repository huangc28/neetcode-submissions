/*
alice: [happy,sad]
[]

map of slice [timestamp, value]
{
	alice: [(1,happy), (2,sad)] 
}


ans=~1,3
target=3
[1, 3]
    m
    r
	l

If target found in the slice, return the target.
If target not found in the slice, return the largest number that is less than the target
*/
type Entry struct {
	Timestamp int
	Value string
}

type TimeMap struct {
	entries map[string][]Entry	
}

func Constructor() TimeMap {
	return TimeMap{
		entries: make(map[string][]Entry),
	}
}

func (this *TimeMap) Set(key string, value string, timestamp int) {
	// If key not exists, create slice of values.
	if _, exists := this.entries[key]; !exists {
		this.entries[key] = make([]Entry, 0)
	}
	this.entries[key] = append(this.entries[key], Entry{ timestamp , value })
}

func (this *TimeMap) Get(key string, timestamp int) string {
	entries, exists := this.entries[key]
	if !exists {
		return ""
	}
	l, r := 0, len(entries)-1
	res := Entry{}
	for l <= r {
		mid := (l+r)/2
		if entries[mid].Timestamp == timestamp { // We found the value
			return entries[mid].Value
		}

		// What if value not found?
		if entries[mid].Timestamp < timestamp { // try to find larger timestamp answer
			res = entries[mid]
			l = mid + 1	
		} else {
			r = mid - 1
		}
	}
	return res.Value
}

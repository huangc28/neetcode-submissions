type Feed struct {
	tweetId int	
	count int
}

type Twitter struct {
	followeeMap map[int]map[int]bool
	userFeeds map[int][]Feed
	count int
}


func Constructor() Twitter {
	return Twitter{
		followeeMap: make(map[int]map[int]bool),
		userFeeds: make(map[int][]Feed),
	}
}


func (this *Twitter) PostTweet(userId int, tweetId int)  {
	this.Follow(userId, userId)

	this.userFeeds[userId] = append(this.userFeeds[userId], Feed{ tweetId, this.count })
	if len(this.userFeeds[userId]) > 10 {
		this.userFeeds[userId] = this.userFeeds[userId][1:]
	} 
	this.count += 1
}

type HeapItem struct {
	followeeId int // 誰的 feed
	feedIdx int // feed idx position
	feed Feed
}

type MaxHeap []HeapItem
func (h MaxHeap) Len() int {
	return len(h)
}
func (h MaxHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}
func (h MaxHeap) Less(i, j int) bool {
	return h[i].feed.count > h[j].feed.count
}
func (h *MaxHeap) Push(x any) {
	*h = append(*h, x.(HeapItem))		
}
func (h *MaxHeap) Pop() any {
	last := (*h)[len(*h)-1]
	*h = (*h)[:len(*h)-1]
	return last
}

func (this *Twitter) GetNewsFeed(userId int) []int {
	res := make([]int, 0, 10)
	h := &MaxHeap{}
	
	// Push the last feed to maxHeap	
	followeeMap := this.followeeMap[userId]
	for followeeId := range followeeMap {
		feeds := this.userFeeds[followeeId]	
		if len(feeds) == 0 {
			continue
		}
		lastIdx := len(feeds)-1
		heap.Push(h, HeapItem{
			followeeId: followeeId,
			feedIdx: lastIdx,
			feed: feeds[lastIdx],
		})
	}

	for len(res) < 10 && h.Len() > 0 {
		item := heap.Pop(h).(HeapItem)	
		res = append(res, item.feed.tweetId)

		nextIdx := item.feedIdx - 1
		if nextIdx >= 0 {
			feeds := this.userFeeds[item.followeeId]
			heap.Push(h, HeapItem{
				followeeId: item.followeeId,
				feedIdx: nextIdx,
				feed: feeds[nextIdx],
			})
		}
	}
	return res 
}


func (this *Twitter) Follow(followerId int, followeeId int)  {
	if this.followeeMap[followerId] == nil {
		this.followeeMap[followerId] = make(map[int]bool)	
	}
	this.followeeMap[followerId][followeeId] = true
}


func (this *Twitter) Unfollow(followerId int, followeeId int)  {
	// You can not unfollow yourself
	if followerId == followeeId {
		return
	}

	if this.followeeMap[followerId] != nil {
		if this.followeeMap[followerId][followeeId] {
			delete(this.followeeMap[followerId], followeeId)
		}	
	}
}

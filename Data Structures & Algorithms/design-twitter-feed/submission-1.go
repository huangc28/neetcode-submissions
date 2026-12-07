/*
maxHeap

Tweet:
	time: 1
	tweeId: 2
	userId: 3

follow map, HashMap -> HashSet of Followee ID :
{
	userC: { userC, userA }
	userB: { userB, userC }
	userA: { userA, userB }
}

news feed map:
{
	userA : [] // list of news feeds
	userB : [] // list of news feeds
	userC : [] // list of news feeds
}

1. When userA posts a tweet, push to the rear of feeds list. If length of news feeds
   is greater than 10, pop the first one out. 

2. When getNewsFeed of userIdA, we iterate through all followee that it follows. Let's say

*/

type Feed struct {
	tweetId int
	count int
}

type Twitter struct {
	// Map of follower and followee: userA is following userB and userC.
	userFollowee map[int]map[int]bool
	// Map user ID and it's posted feed id.
	userFeeds map[int][]Feed 
	// count, used as tweet id.
	count int
}


func Constructor() Twitter {
	return Twitter{
		userFollowee: make(map[int]map[int]bool),
		userFeeds: make(map[int][]Feed),
	}
}


func (this *Twitter) PostTweet(userId int, tweetId int)  {
	// Makesure the poster follows itself
	this.Follow(userId, userId)

	this.userFeeds[userId] = append(this.userFeeds[userId], Feed{ tweetId, this.count })
	if len(this.userFeeds[userId]) > 10 {
		this.userFeeds[userId] = this.userFeeds[userId][1:]
	}
	this.count += 1
}

type HeapItem struct {
	followeeId int // Which person's tweet.
	feedIdx int // Position of feed in userFeed[followeeId].
	f Feed
}

type MaxHeap []HeapItem

func (h MaxHeap) Len() int { return len(h) }
func (h MaxHeap) Less(i, j int) bool {
	// count 越大越新 => maxHeap
	return h[i].f.count > h[j].f.count
}
func (h MaxHeap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *MaxHeap) Push(x any) {
	*h = append(*h, x.(HeapItem))
}

func (h *MaxHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}

func (this *Twitter) GetNewsFeed(userId int) []int {
// 確保自己 follow 自己（避免沒 follow map 時拿不到自己的 tweets）
	this.Follow(userId, userId)

	res := make([]int, 0, 10)
	h := &MaxHeap{}
	heap.Init(h)

	// 1) 把「每個 followee 的最新一則」丟進 heap（每人最多 1 則）
	for followeeId := range this.userFollowee[userId] {
		feeds := this.userFeeds[followeeId]
		if len(feeds) == 0 {
			continue
		}
		lastIdx := len(feeds) - 1
		heap.Push(h, HeapItem{
			followeeId: followeeId,
			feedIdx: lastIdx,
			f:   feeds[lastIdx],
		})
	}

	// 2) 最多 pop 10 次：拿出最新的 tweetId；再補同一人的下一則（更舊的）
	for len(res) < 10 && h.Len() > 0 {
		item := heap.Pop(h).(HeapItem)
		res = append(res, item.f.tweetId)

		nextIdx := item.feedIdx - 1
		if nextIdx >= 0 {
			feeds := this.userFeeds[item.followeeId]
			heap.Push(h, HeapItem{
				followeeId: item.followeeId,
				feedIdx: nextIdx,
				f:   feeds[nextIdx],
			})
		}
	}

	return res
}


func (this *Twitter) Follow(followerId int, followeeId int)  {
	if this.userFollowee[followerId] == nil {
    	this.userFollowee[followerId] = make(map[int]bool)
	}
	this.userFollowee[followerId][followeeId] = true
}


func (this *Twitter) Unfollow(followerId int, followeeId int)  {
	if followerId == followeeId {
		return
	} 
	
	if _, following := this.userFollowee[followerId][followeeId]; following {
		delete(this.userFollowee[followerId], followeeId)
	}
}

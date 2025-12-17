package second

type LRUList struct {
	key, value int
	pre, next  *LRUList
}

func initLRUList(k, v int) *LRUList {
	return &LRUList{key: k, value: v}
}

type LRUCache struct {
	size, capacity int
	head, tail     *LRUList
	mapCache       map[int]*LRUList
}

func Constructor(capacity int) LRUCache {
	l := LRUCache{
		size:     0,
		capacity: capacity,
		head:     initLRUList(0, 0),
		tail:     initLRUList(0, 0),
		mapCache: map[int]*LRUList{},
	}
	l.head.next = l.tail
	l.tail.pre = l.head
	return l
}

func (this *LRUCache) Get(key int) int {
	if _, ok := this.mapCache[key]; !ok {
		return -1
	}
	node := this.mapCache[key]
	this.MoveToHead(node)
	return node.value
}

func (this *LRUCache) Put(key int, value int) {
	if _, ok := this.mapCache[key]; !ok {
		node := initLRUList(key, value)
		this.mapCache[key] = node
		this.AddtoHead(node)
		this.size++
		if this.size > this.capacity {
			tail := this.TailNode()
			delete(this.mapCache, tail.key)
			this.size--
		}
		return
	}
	node := this.mapCache[key]
	node.value = value
	this.AddtoHead(node)
	return
}

func (this *LRUCache) AddtoHead(node *LRUList) {
	node.pre = this.head
	node.next = this.head.next
	this.head.next.pre = node
	this.head.next = node
}

func (this *LRUCache) RemoveNode(node *LRUList) {
	node.pre.next = node.next
	node.next.pre = node.pre
}

func (this *LRUCache) MoveToHead(node *LRUList) {
	this.RemoveNode(node)
	this.AddtoHead(node)
}

func (this *LRUCache) TailNode() *LRUList {
	tailNode := this.tail.pre
	this.RemoveNode(tailNode)
	return tailNode
}

// 数组经典回顾
func search(nums []int, target int) int {
	l, r := 0, len(nums)-1
	for l <= r {
		mid := l + (r-l)/2
		if nums[mid] == target {
			return mid
		} else if nums[mid] > target {
			r = mid - 1
		} else {
			l = mid + 1
		}
	}
	return -1
}

// 搜索插入的位置
func searchInsert(nums []int, target int) int {
	l, r := 0, len(nums)-1
	for l <= r {
		mid := l + (r-l)/2
		if nums[mid] == target {
			return mid
		} else if nums[mid] > target {
			r = mid - 1
		} else {
			l = mid + 1
		}
	}
	return l
}

// 查找第一个和最后一个元素
func searchRange(nums []int, target int) []int {
	lIndex := rangeUse(nums, target)
	if lIndex == len(nums) || nums[lIndex] != target {
		return []int{-1, -1}
	}
	rIndex := rangeUse(nums, target+1) - 1
	return []int{lIndex, rIndex}
}

func rangeUse(nums []int, target int) int {
	l, r := 0, len(nums)
	for l < r {
		mid := l + (r-l)/2
		if nums[mid] >= target {
			r = mid
		} else {
			l = mid + 1
		}
	}
	return l
}

// 移除元素
func removeElement(nums []int, val int) int {
	l, r := 0, len(nums)-1
	for l <= r {
		for l <= r && nums[l] != val {
			l++
		}
		for l <= r && nums[r] == val {
			r--
		}
		if l <= r {
			nums[l], nums[r] = nums[r], nums[l]
		}
	}
	return l
}

// 删除有序数组中的重复项
func removeDuplicates(nums []int) int {
	show := 1
	if len(nums) == 0 {
		return 0
	}
	for fast := 1; fast < len(nums); fast++ {
		if nums[fast] == nums[fast-1] {
			continue
		}
		nums[show] = nums[fast]
		show++
	}
	return show
}

func search2Range(nums []int, target int) []int {
	l := rrErFenchaozhao(nums, target)
	if l == len(nums) || nums[l] == target {
		return []int{-1, -1}
	}
	r := rrErFenchaozhao(nums, target+1) - 1
	return []int{l, r}
}

func rrErFenchaozhao(nums []int, target int) int {
	l, r := 0, len(nums)-1
	for l <= r {
		mid := l + (r-l)/2
		if nums[mid] >= target {
			r = mid - 1
		} else {
			l = mid + 1
		}
	}
	return l
}

func minSubArrayLen(target int, nums []int) int {
	// 长度最小的子数组
	left, sum := 0, 0
	ans := len(nums) + 1
	for right, num := range nums {
		sum += num
		for sum >= target {
			ans = min(ans, right-left+1)
			sum -= nums[left]
			left++
		}
		right++
	}
	if ans == len(nums)+1 {
		return 0
	}
	return ans
}

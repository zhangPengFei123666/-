package first

import "sort"

func qremoveElements(head *ListNode, val int) *ListNode {
	dummy := &ListNode{Next: head}
	cur := dummy
	for cur != nil && cur.Next != nil {
		if cur.Next.Val == val {
			cur.Next = cur.Next.Next
		} else {
			cur = cur.Next
		}
	}
	return dummy.Next
}

func dreverseList(head *ListNode) *ListNode {
	var pre *ListNode
	for head != nil {
		nxt := head.Next
		head.Next = pre
		pre = head
		head = nxt
	}
	return pre
}

func huanxinglian(head *ListNode) bool {
	show, fast := head, head
	for fast != nil && fast.Next != nil {
		show = show.Next
		fast = fast.Next.Next
		if show == fast {
			return true
		}
	}
	return false
}

func huanTestDemo(head *ListNode) *ListNode {
	show, fast := head, head
	for fast != nil && fast.Next != nil {
		show = show.Next
		fast = fast.Next.Next
		if show == fast {
			for show != head {
				show = show.Next
				head = head.Next
			}
			return head
		}
	}
	return nil
}

// 排序链表
func hebingUse(l1, l2 *ListNode) *ListNode {
	dummy := &ListNode{}
	cur := dummy
	for l1 != nil && l2 != nil {
		if l1.Val < l2.Val {
			cur.Next = l1
			l1 = l1.Next
		} else {
			cur.Next = l2
			l2 = l2.Next
		}

		cur = cur.Next
	}
	if l1 != nil {
		cur.Next = l1
	} else {
		cur.Next = l2
	}
	return dummy.Next
}

func guiBing(head, tail *ListNode) *ListNode {
	if head == nil {
		return head
	}
	if head.Next == tail {
		head.Next = nil
		return head
	}
	show, fast := head, head
	for fast != tail {
		show = show.Next
		fast = fast.Next
		if fast != tail {
			fast = fast.Next
		}
	}

	return hebingUse(guiBing(head, show), guiBing(show, tail))
}

func sort1List(head *ListNode) *ListNode {
	return guiBing(head, nil)
}

// 链表的倒数第n个节点
func trainingPlan(head *ListNode, cnt int) *ListNode {
	dummy := &ListNode{Next: head}
	show, fast := dummy, dummy
	for i := 0; i < cnt; i++ {
		fast = fast.Next
	}

	for fast.Next != nil {
		show = show.Next
		fast = fast.Next
	}
	return show.Next
}

func shantrainingPlan(head *ListNode, cnt int) *ListNode {
	dummy := &ListNode{Next: head}
	show, fast := dummy, dummy
	for i := 0; i < cnt; i++ {
		fast = fast.Next
	}

	for fast.Next != nil {
		show = show.Next
		fast = fast.Next
	}
	show.Next = show.Next.Next
	return dummy.Next
}

func twoSum(nums []int, target int) []int {
	hMap := make(map[int]int, 0)
	for i, num := range nums {
		if v, ok := hMap[target-num]; ok {
			return []int{i, v}
		}
		hMap[num] = i
	}
	return nil
}

// 三数之和
func threeSum(nums []int) [][]int {
	ans := make([][]int, 0)
	sort.Ints(nums)
	n := len(nums)
	for i, x := range nums[0 : n-2] {
		if i > 0 && x == nums[i-1] {
			continue
		}

		l, r := i+1, n-1
		for l < r {
			sum := x + nums[l] + nums[r]
			if sum > 0 {
				r--
			} else if sum < 0 {
				l++
			} else {
				ans = append(ans, []int{x, nums[l], nums[r]})
				l++
				for l < r && nums[l] == nums[l-1] {
					l++
				}
				r--
				for l < r && nums[r] == nums[r+1] {
					r--
				}
			}
		}
	}
	return ans
}

func fib(n int) int {
	if n <= 1 {
		return n
	}
	dp := make([]int, n+1)
	dp[0] = 0
	dp[1] = 1
	dp[2] = 3
	for i := 2; i <= n; i++ {
		dp[i] = dp[i-1] + dp[i-2]
	}
	return dp[n]
}

// 合并k个链表
func sortList1(head *ListNode) *ListNode {
	return guibing(head, nil)
}

func guibing(head, tail *ListNode) *ListNode {
	if head == nil {
		return head
	}
	if head.Next == tail {
		head.Next = nil
		return head
	}
	fast, show := head, head
	for fast != tail {
		fast = fast.Next
		show = show.Next
		if fast != tail {
			fast = fast.Next
		}
	}
	return hebingLiang(guibing(head, show), guibing(show, tail))
}

func hebingLiang(l1, l2 *ListNode) *ListNode {
	dummy := &ListNode{}
	cur := dummy
	for l1 != nil && l2 != nil {
		if l1.Val < l2.Val {
			cur.Next = l1
			l1 = l1.Next
		} else {
			cur.Next = l2
			l2 = l2.Next
		}
		cur = cur.Next
	}
	if l1 != nil {
		cur.Next = l1
	} else {
		cur.Next = l2
	}
	return dummy.Next
}

func mergeKLists2(lists []*ListNode) *ListNode {
	if len(lists) == 0 {
		return nil
	}
	if len(lists) == 1 {
		return lists[0]
	}
	m := len(lists)
	l := lists[:m/2]
	r := lists[m/2:]
	return hebingLiang(mergeKLists2(l), mergeKLists2(r))
}

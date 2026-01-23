package first

import "math"

func removeElement1s(head *ListNode, val int) *ListNode {
	dummy := &ListNode{Next: head}
	cur := dummy
	for cur != nil && cur.Next != nil {
		if cur.Next.Val == val {
			cur.Next = cur.Next.Next
		} else {
			cur = cur.Next
		}
		//cur = cur.Next  // 这样会无论删不删都会执行 是错的
	}
	return dummy.Next
}

func lengthOfLongestSubstring(s string) int {
	ans := 0
	left := 0
	cntS := make([]bool, 128)
	for i, c := range s {
		for cntS[c] {
			cntS[s[left]] = false
			left++

		}
		cntS[c] = true
		ans = max(ans, i-left+1)
	}
	return ans
}

func reversesList(head *ListNode) *ListNode {
	var pre *ListNode
	for head != nil {
		nxt := head.Next
		head.Next = pre
		pre = head
		head = nxt
	}
	return pre
}

// 接雨水
func trap(height []int) int {
	l, r, ans, ansLeft, ansRight := 0, len(height)-1, 0, height[0], height[len(height)-1]
	for l < r {
		ansLeft = max(ansLeft, height[l])
		ansRight = max(ansRight, height[r])
		if ansLeft < ansRight {
			ans += ansLeft - height[l]
			l++
		} else {
			ans += ansRight - height[r]
			r--
		}
	}
	return ans
}

// 最大子数组之和
func maxSubArray(nums []int) int {
	cunS, preS := 0, 0
	ans := math.MinInt
	for _, num := range nums {
		cunS += num
		ans = max(ans, cunS-preS)
		preS = min(preS, cunS)
	}
	return ans
}

package first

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

// package main

// import "fmt"

// var cap int

// type Node struct {
// 	val   int
// 	child []*Node
// }

// func NewNode(val int) *Node {
// 	return &Node{
// 		val:   val,
// 		child: []*Node{},
// 	}
// }

// func (t *Node) Insert(val int) {
// 	queue := []*Node{t}

// 	for len(queue) > 0 {
// 		cur := queue[0]
// 		queue = queue[1:]

// 		if len(cur.child) < cap {
// 			cur.child = append(cur.child, NewNode(val))
// 			return
// 		}
// 		for _, child := range cur.child {
// 			queue = append(queue, child)
// 		}
// 	}
// }

// func (t *Node) Print() {
// 	if t == nil {
// 		return
// 	}

// 	queue := []*Node{t}

// 	for len(queue) > 0 {
// 		cur := queue[0]
// 		queue = queue[1:]

// 		fmt.Print(cur.val, " ")

// 		for _, c := range cur.child {
// 			queue = append(queue, c)
// 		}
// 	}

// 	fmt.Println()
// }

// func main() {
// 	t := NewNode(5)
// 	cap = 5

// 	for i := range 20 {
// 		t.Insert(i)
// 	}

// 	t.Print()
// }



// You can edit this code!
// Click here and start typing.
package main

import "fmt"

const size int = 5

type Node struct {
	Val      int
	children [size]*Node
}

func NewNode(val int) *Node {
	return &Node{
		Val:      val,
		children: [size]*Node{},
	}
}

func (t *Node) Insert(val int) {
	queue := []*Node{t}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		for i, child := range cur.children {
			if child == nil {
				cur.children[i] = NewNode(val)
				return
			} else {
				queue = append(queue, child)
			}
		}
	}
}

func (t *Node) Print() {
	queue := []*Node{t}

	for len(queue) > 0 {
		cur := queue[0]
		fmt.Println(cur.Val)
		queue = queue[1:]

		for i, child := range cur.children {
			if cur.children[i] != nil {
				queue = append(queue, child)

			}

		}

	}
}

func main() {
	ar := []int{2, 3, 43, 2, 34, 325, 3, 432, 1, 23, 432, 12, 3453, 43, 43}

	t := NewNode(53)

	for _, v := range ar {
		t.Insert(v)
	}

	t.Print()
}
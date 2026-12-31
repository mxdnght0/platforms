package lab5

type MSObject struct {
	Marked   bool
	Children []*MSObject
}

type MSHeap struct {
	Roots []*MSObject
	Heap  []*MSObject
}

func (h *MSHeap) NewObject(children ...*MSObject) *MSObject {
	object := &MSObject{Children: append([]*MSObject(nil), children...)}
	h.Heap = append(h.Heap, object)
	return object
}

func (h *MSHeap) AddRoot(object *MSObject) {
	if object != nil {
		h.Roots = append(h.Roots, object)
	}
}

func (h *MSHeap) RemoveRoot(object *MSObject) {
	for i, root := range h.Roots {
		if root == object {
			h.Roots = append(h.Roots[:i], h.Roots[i+1:]...)
			return
		}
	}
}

func (h *MSHeap) Mark() {
	worklist := make([]*MSObject, 0, len(h.Roots))
	for _, root := range h.Roots {
		if root != nil && !root.Marked {
			root.Marked = true
			worklist = append(worklist, root)
		}
	}

	for len(worklist) > 0 {
		last := len(worklist) - 1
		object := worklist[last]
		worklist = worklist[:last]

		for _, child := range object.Children {
			if child != nil && !child.Marked {
				child.Marked = true
				worklist = append(worklist, child)
			}
		}
	}
}

func (h *MSHeap) Sweep() int {
	live := make(map[*MSObject]bool, len(h.Heap))
	survivors := make([]*MSObject, 0, len(h.Heap))
	freed := 0

	for _, object := range h.Heap {
		if object.Marked {
			live[object] = true
			object.Marked = false
			survivors = append(survivors, object)
		} else {
			freed++
		}
	}

	for _, object := range survivors {
		children := object.Children[:0]
		for _, child := range object.Children {
			if child != nil && live[child] {
				children = append(children, child)
			}
		}
		object.Children = children
	}

	roots := h.Roots[:0]
	for _, root := range h.Roots {
		if root != nil && live[root] {
			roots = append(roots, root)
		}
	}

	h.Roots = roots
	h.Heap = survivors
	return freed
}

func (h *MSHeap) Collect() int {
	h.Mark()
	return h.Sweep()
}

package lab5

import "fmt"

type CopyRef int

const NullCopyRef CopyRef = -1

type CopyObject struct {
	Children  []CopyRef
	Forwarded bool
	Forward   CopyRef
}

type CopyHeap struct {
	From  []CopyObject
	To    []CopyObject
	Roots []CopyRef
	Size  int
}

func NewCopyHeap(size int) *CopyHeap {
	return &CopyHeap{
		From: make([]CopyObject, 0, size),
		To:   make([]CopyObject, 0, size),
		Size: size,
	}
}

func (h *CopyHeap) Allocate(children ...CopyRef) (CopyRef, error) {
	if len(h.From) >= h.Size {
		return NullCopyRef, fmt.Errorf("copying heap is full")
	}
	object := CopyObject{Children: append([]CopyRef(nil), children...)}
	h.From = append(h.From, object)
	return CopyRef(len(h.From) - 1), nil
}

func (h *CopyHeap) AddRoot(ref CopyRef) {
	if ref != NullCopyRef {
		h.Roots = append(h.Roots, ref)
	}
}

func (h *CopyHeap) validFrom(ref CopyRef) bool {
	return ref >= 0 && int(ref) < len(h.From)
}


func (h *CopyHeap) Collect() error {
	toSpace := h.To[:0]
	forwarded := make([]CopyRef, len(h.Roots))

	copyObject := func(ref CopyRef) (CopyRef, error) { return NullCopyRef, nil }
	copyObject = func(ref CopyRef) (CopyRef, error) {
		if ref == NullCopyRef {
			return NullCopyRef, nil
		}
		if !h.validFrom(ref) {
			return NullCopyRef, fmt.Errorf("invalid from-space reference %d", ref)
		}

		object := &h.From[ref]
		if object.Forwarded {
			return object.Forward, nil
		}
		if len(toSpace) >= h.Size {
			return NullCopyRef, fmt.Errorf("to-space is too small")
		}

		newRef := CopyRef(len(toSpace))
		toSpace = append(toSpace, CopyObject{
			Children: append([]CopyRef(nil), object.Children...),
		})
		object.Forwarded = true
		object.Forward = newRef
		return newRef, nil
	}

	for i, root := range h.Roots {
		newRoot, err := copyObject(root)
		if err != nil {
			h.clearForwarding()
			return err
		}
		forwarded[i] = newRoot
	}

	for scan := 0; scan < len(toSpace); scan++ {
		for i, child := range toSpace[scan].Children {
			newChild, err := copyObject(child)
			if err != nil {
				h.clearForwarding()
				return err
			}
			toSpace[scan].Children[i] = newChild
		}
	}

	oldFrom := h.From
	h.From = toSpace
	h.To = oldFrom[:0]
	h.Roots = forwarded
	return nil
}

func (h *CopyHeap) clearForwarding() {
	for i := range h.From {
		h.From[i].Forwarded = false
		h.From[i].Forward = NullCopyRef
	}
}

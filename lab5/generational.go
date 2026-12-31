package lab5

import "fmt"

type Generation uint8

const (
	Nursery Generation = iota
	Old
)

type GenRef struct {
	Generation Generation
	Index      int
}

var NullGenRef = GenRef{Generation: Nursery, Index: -1}

type GenObject struct {
	Children  []GenRef
	Age       int
	Marked    bool
	Forwarded bool
	Forward   GenRef
}

type GenHeap struct {
	Nursery      []*GenObject
	NurseryTo    []*GenObject
	Old          []*GenObject
	Roots        []GenRef
	Remembered   map[int]bool
	NurserySize  int
	OldSize      int
	PromotionAge int
}

func NewGenHeap(nurserySize, oldSize, promotionAge int) *GenHeap {
	return &GenHeap{
		Nursery:      make([]*GenObject, 0, nurserySize),
		NurseryTo:    make([]*GenObject, 0, nurserySize),
		Old:          make([]*GenObject, 0, oldSize),
		Remembered:   make(map[int]bool),
		NurserySize:  nurserySize,
		OldSize:      oldSize,
		PromotionAge: promotionAge,
	}
}

func (h *GenHeap) AllocateNursery(children ...GenRef) (GenRef, error) {
	if len(h.Nursery) >= h.NurserySize {
		return NullGenRef, fmt.Errorf("nursery is full")
	}
	object := &GenObject{Children: append([]GenRef(nil), children...)}
	h.Nursery = append(h.Nursery, object)
	return GenRef{Generation: Nursery, Index: len(h.Nursery) - 1}, nil
}

func (h *GenHeap) AllocateOld(children ...GenRef) (GenRef, error) {
	if len(h.Old) >= h.OldSize {
		return NullGenRef, fmt.Errorf("old generation is full")
	}
	object := &GenObject{Children: append([]GenRef(nil), children...)}
	h.Old = append(h.Old, object)
	return GenRef{Generation: Old, Index: len(h.Old) - 1}, nil
}

func (h *GenHeap) AddRoot(ref GenRef) {
	if ref != NullGenRef {
		h.Roots = append(h.Roots, ref)
	}
}

func (h *GenHeap) valid(ref GenRef) bool {
	if ref == NullGenRef || ref.Index < 0 {
		return false
	}
	if ref.Generation == Nursery {
		return ref.Index < len(h.Nursery) && h.Nursery[ref.Index] != nil
	}
	return ref.Generation == Old && ref.Index < len(h.Old) && h.Old[ref.Index] != nil
}

func (h *GenHeap) object(ref GenRef) *GenObject {
	if ref.Generation == Nursery {
		return h.Nursery[ref.Index]
	}
	return h.Old[ref.Index]
}

func (h *GenHeap) WriteChild(from GenRef, childIndex int, to GenRef) error {
	if !h.valid(from) || childIndex < 0 {
		return fmt.Errorf("invalid source reference or child index")
	}
	object := h.object(from)
	if childIndex >= len(object.Children) {
		return fmt.Errorf("child index is out of range")
	}
	object.Children[childIndex] = to
	if from.Generation == Old && to.Generation == Nursery {
		h.Remembered[from.Index] = true
	}
	return nil
}

func (h *GenHeap) rebuildRememberedSet() {
	h.Remembered = make(map[int]bool)
	for index, object := range h.Old {
		if object == nil {
			continue
		}
		for _, child := range object.Children {
			if child.Generation == Nursery && h.valid(child) {
				h.Remembered[index] = true
				break
			}
		}
	}
}

func (h *GenHeap) MinorGC() error {
	oldNursery := h.Nursery
	toSpace := h.NurseryTo[:0]
	work := make([]GenRef, 0)

	copyYoung := func(ref GenRef) (GenRef, error) { return NullGenRef, nil }
	copyYoung = func(ref GenRef) (GenRef, error) {
		if ref == NullGenRef || ref.Generation == Old {
			return ref, nil
		}
		if ref.Index < 0 || ref.Index >= len(oldNursery) || oldNursery[ref.Index] == nil {
			return NullGenRef, fmt.Errorf("invalid nursery reference")
		}

		object := oldNursery[ref.Index]
		if object.Forwarded {
			return object.Forward, nil
		}

		age := object.Age + 1
		var newRef GenRef
		if age >= h.PromotionAge {
			index, err := h.allocateOldCopy(object)
			if err != nil {
				return NullGenRef, err
			}
			newRef = GenRef{Generation: Old, Index: index}
			h.Old[index].Age = age
		} else {
			if len(toSpace) >= h.NurserySize {
				return NullGenRef, fmt.Errorf("nursery to-space is too small")
			}
			newRef = GenRef{Generation: Nursery, Index: len(toSpace)}
			toSpace = append(toSpace, &GenObject{
				Children: append([]GenRef(nil), object.Children...),
				Age:      age,
			})
		}

		object.Forwarded = true
		object.Forward = newRef
		work = append(work, newRef)
		return newRef, nil
	}

	for i, root := range h.Roots {
		newRoot, err := copyYoung(root)
		if err != nil {
			h.clearNurseryForwarding(oldNursery)
			return err
		}
		h.Roots[i] = newRoot
	}

	for oldIndex := range h.Remembered {
		if oldIndex >= len(h.Old) || h.Old[oldIndex] == nil {
			continue
		}
		object := h.Old[oldIndex]
		for i, child := range object.Children {
			newChild, err := copyYoung(child)
			if err != nil {
				h.clearNurseryForwarding(oldNursery)
				return err
			}
			object.Children[i] = newChild
		}
	}

	for scan := 0; scan < len(work); scan++ {
		ref := work[scan]
		object := h.object(ref)
		for i, child := range object.Children {
			newChild, err := copyYoung(child)
			if err != nil {
				h.clearNurseryForwarding(oldNursery)
				return err
			}
			object.Children[i] = newChild
		}
	}

	h.Nursery = toSpace
	h.NurseryTo = oldNursery[:0]
	h.rebuildRememberedSet()
	return nil
}

func (h *GenHeap) allocateOldCopy(source *GenObject) (int, error) {
	if len(h.Old) >= h.OldSize {
		return -1, fmt.Errorf("old generation is full")
	}
	h.Old = append(h.Old, &GenObject{
		Children: append([]GenRef(nil), source.Children...),
		Age:      source.Age + 1,
	})
	return len(h.Old) - 1, nil
}

func (h *GenHeap) clearNurseryForwarding(nursery []*GenObject) {
	for _, object := range nursery {
		if object != nil {
			object.Forwarded = false
			object.Forward = NullGenRef
		}
	}
}

func (h *GenHeap) MajorGC() int {
	work := make([]GenRef, 0)
	mark := func(ref GenRef) {
		if ref.Generation != Old || !h.valid(ref) {
			return
		}
		object := h.Old[ref.Index]
		if !object.Marked {
			object.Marked = true
			work = append(work, ref)
		}
	}

	for _, root := range h.Roots {
		mark(root)
	}
	for _, object := range h.Nursery {
		if object == nil {
			continue
		}
		for _, child := range object.Children {
			mark(child)
		}
	}

	for len(work) > 0 {
		ref := work[len(work)-1]
		work = work[:len(work)-1]
		for _, child := range h.Old[ref.Index].Children {
			mark(child)
		}
	}

	freed := 0
	for i, object := range h.Old {
		if object == nil {
			continue
		}
		if object.Marked {
			object.Marked = false
		} else {
			h.Old[i] = nil
			freed++
		}
	}
	h.rebuildRememberedSet()
	return freed
}

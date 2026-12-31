package lab5

import "testing"

func TestMarkAndSweep(t *testing.T) {
	heap := &MSHeap{}
	root := heap.NewObject()
	a := heap.NewObject()
	b := heap.NewObject()
	root.Children = []*MSObject{a}
	a.Children = []*MSObject{b}
	b.Children = []*MSObject{a}
	heap.AddRoot(root)
	heap.NewObject()
	heap.NewObject()

	freed := heap.Collect()
	if freed != 2 || len(heap.Heap) != 3 {
		t.Fatalf("expected 2 freed and 3 live objects, got %d and %d", freed, len(heap.Heap))
	}
	for _, object := range heap.Heap {
		if object.Marked {
			t.Fatal("surviving mark was not reset")
		}
		for _, child := range object.Children {
			if child == nil {
				t.Fatal("live object contains nil child")
			}
		}
	}
	t.Logf("mark-and-sweep: live=%d, freed=%d, cycle preserved=%v", len(heap.Heap), freed, a.Children[0] == b && b.Children[0] == a)
}

func TestCopyingGC(t *testing.T) {
	heap := NewCopyHeap(8)
	a, err := heap.Allocate()
	if err != nil {
		t.Fatal(err)
	}
	b, err := heap.Allocate(a)
	if err != nil {
		t.Fatal(err)
	}
	heap.From[a].Children = []CopyRef{b}
	_, err = heap.Allocate()
	if err != nil {
		t.Fatal(err)
	}
	heap.AddRoot(a)

	if err := heap.Collect(); err != nil {
		t.Fatal(err)
	}
	if len(heap.From) != 2 || heap.Roots[0] != 0 {
		t.Fatalf("expected two copied objects and root 0, got %d and %d", len(heap.From), heap.Roots[0])
	}
	if heap.From[0].Children[0] != 1 || heap.From[1].Children[0] != 0 {
		t.Fatal("cycle references were not updated after copying")
	}
	t.Logf("copying GC: from-space live=%d, unreachable objects skipped=1, cycle preserved=true", len(heap.From))
}

func TestCopyingGCOutOfMemory(t *testing.T) {
	heap := NewCopyHeap(2)
	a, err := heap.Allocate()
	if err != nil {
		t.Fatal(err)
	}
	b, err := heap.Allocate(a)
	if err != nil {
		t.Fatal(err)
	}
	heap.From[a].Children = []CopyRef{b}
	heap.Size = 1
	heap.AddRoot(a)
	if err := heap.Collect(); err == nil {
		t.Fatal("expected to-space overflow")
	}
}

func TestGenerationalGC(t *testing.T) {
	heap := NewGenHeap(8, 8, 2)
	parent, err := heap.AllocateNursery()
	if err != nil {
		t.Fatal(err)
	}
	child, err := heap.AllocateNursery()
	if err != nil {
		t.Fatal(err)
	}
	if err := heap.WriteChild(parent, 0, child); err == nil {
		t.Fatal("expected child index error for empty object")
	}
	heap.Nursery[parent.Index].Children = []GenRef{child}
	heap.AddRoot(parent)

	if err := heap.MinorGC(); err != nil {
		t.Fatal(err)
	}
	if len(heap.Nursery) != 2 || heap.Roots[0].Generation != Nursery {
		t.Fatalf("expected two young objects after first minor GC")
	}
	if err := heap.MinorGC(); err != nil {
		t.Fatal(err)
	}
	if heap.Roots[0].Generation != Old {
		t.Fatal("root object was not promoted")
	}

	newChild, err := heap.AllocateNursery()
	if err != nil {
		t.Fatal(err)
	}
	oldParent := heap.Roots[0]
	heap.Old[oldParent.Index].Children = []GenRef{newChild}
	if err := heap.WriteChild(oldParent, 0, newChild); err != nil {
		t.Fatal(err)
	}
	if !heap.Remembered[oldParent.Index] {
		t.Fatal("write barrier did not add old object to remembered set")
	}
	if err := heap.MinorGC(); err != nil {
		t.Fatal(err)
	}
	if len(heap.Nursery) != 1 {
		t.Fatalf("remembered old object did not preserve young child")
	}

	garbage, err := heap.AllocateOld()
	if err != nil {
		t.Fatal(err)
	}
	freed := heap.MajorGC()
	if freed != 2 || heap.Old[garbage.Index] != nil {
		t.Fatalf("expected two unreachable old objects to be collected, freed=%d", freed)
	}
	t.Logf("generational GC: promoted=true, remembered-set-size=%d, major-freed=%d", len(heap.Remembered), freed)
}

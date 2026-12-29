package dice

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
)

func TestWalk(t *testing.T) {
	pair := MustNewRollerGroup(&RollerProperties{Type: TypePolyhedron, Size: 6, Count: 2})
	last := &Die{Size: 8}
	root := Group{pair, nil, &Group{Group{}, last}, (*Group)(nil), (*Die)(nil), (*RollerGroup)(nil)}
	var visited []Roller
	err := Walk(root, func(r Roller) error {
		visited = append(visited, r)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []Roller{root, pair, pair.Group[0], pair.Group[1], root[2], Group{}, last}
	if !reflect.DeepEqual(visited, want) {
		t.Errorf("visited %#v, want %#v", visited, want)
	}
}

func TestWalkStopsOnError(t *testing.T) {
	stop := errors.New("stop")
	first := &Die{Size: 4}
	root := Group{Group{first, &Die{Size: 8}}, &Die{Size: 12}}
	calls := 0
	err := Walk(root, func(r Roller) error {
		calls++
		if r == first {
			return stop
		}
		return nil
	})
	if err != stop || calls != 3 {
		t.Errorf("got %v after %d visits, want stop after 3", err, calls)
	}
}

func ExampleWalk() {
	pool := Group{
		MustNewRollerGroup(&RollerProperties{Type: TypePolyhedron, Count: 2, Size: 6}),
		MustNewDie(&RollerProperties{Type: TypePolyhedron, Size: 8}),
	}
	_ = Walk(pool, func(r Roller) error {
		if d, ok := r.(*Die); ok {
			fmt.Println(d.Size)
		}
		return nil
	})
	// Output:
	// 6
	// 6
	// 8
}

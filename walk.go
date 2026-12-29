package dice

// WalkFunc processes one Roller. Returning an error stops the walk.
type WalkFunc func(Roller) error

// Walk visits root and its descendants in depth-first order, calling fn on
// each group before its children. Children are visited in slice order. A
// RollerGroup is visited once, without a separate visit to its embedded Group.
//
// Walk skips nil entries and never follows Parent links. The children must
// form a tree. Walk returns the first error from fn, or nil on completion.
func Walk(root Roller, fn WalkFunc) error {
	var children Group
	switch r := root.(type) {
	case nil:
		return nil
	case *Die:
		if r == nil {
			return nil
		}
	case Group:
		children = r
	case *Group:
		if r == nil {
			return nil
		}
		children = *r
	case *RollerGroup:
		if r == nil {
			return nil
		}
		children = r.Group
	}

	if err := fn(root); err != nil {
		return err
	}
	for _, child := range children {
		if err := Walk(child, fn); err != nil {
			return err
		}
	}
	return nil
}

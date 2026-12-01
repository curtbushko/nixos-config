package workflow

import "fmt"

// Composition is checked before Runtime launch without requiring Runtime to
// select the Director's worker bindings. Those are checked before child dispatch.
func checkComposition(d *database, t Template, stack map[string]bool) error {
	key := t.Ref().String()
	if stack[key] {
		return fmt.Errorf("recursive template composition")
	}
	stack[key] = true
	defer delete(stack, key)
	for _, g := range t.Children {
		child, ok := d.Templates[g.Template.String()]
		if !ok {
			return fmt.Errorf("unknown child template %s", g.Template.String())
		}
		if err := checkComposition(d, child.Template, stack); err != nil {
			return err
		}
	}
	return nil
}

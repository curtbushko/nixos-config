package workflow

import (
	"context"
	"fmt"
)

func (e *Engine) SetEpicStatus(ctx context.Context, key, from, to string) error {
	return e.tx(ctx, func(d *database) error {
		item, ok := d.Items[key]
		if !ok || item.IssueType != "Epic" {
			return fmt.Errorf("only human-owned Epics use this interface")
		}
		if item.Status != StatusName(from) {
			return fmt.Errorf("Epic status changed; expected current from status")
		}
		var category StatusCategory
		found := false
		for _, installed := range d.Templates {
			if installed.Template.IssueType != "Epic" {
				continue
			}
			for _, status := range installed.Template.Statuses {
				if status.Name == StatusName(to) {
					if found && category != status.Category {
						return fmt.Errorf("conflicting Epic status categories")
					}
					found = true
					category = status.Category
				}
			}
		}
		if !found {
			return fmt.Errorf("Epic status must be declared by an installed template")
		}
		item.Status = StatusName(to)
		d.Items[key] = item
		return nil
	})
}

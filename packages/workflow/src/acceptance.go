package workflow

import "fmt"

func revisionIdentity(value any) string {
	var r Revision
	if err := convert(value, &r); err != nil || r.Repository == "" || r.Commit == "" {
		return ""
	}
	r.Workspace = ""
	return digest(r)
}
func assessAcceptance(inputs, outputs Values) error {
	var work WorkItem
	if err := convert(inputs["workItem"], &work); err != nil {
		return err
	}
	assessment, ok := object(outputs["assessment"])
	if !ok {
		return fmt.Errorf("Story acceptance requires criterion-keyed assessment")
	}
	for _, criterion := range work.AcceptanceCriteria {
		finding, ok := object(assessment[criterion.ID])
		if !ok || finding["outcome"] != "pass" {
			return fmt.Errorf("acceptance %s is unmet/unverified", criterion.ID)
		}
		evidence, _ := finding["evidence"].(string)
		if evidence == "" {
			return fmt.Errorf("acceptance %s has no scenario evidence", criterion.ID)
		}
	}
	return nil
}

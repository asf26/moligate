package service

import (
	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
)

// LogMessagesFromText wraps already-rendered log text for the Message-based
// log API. Empty text yields a nil slice so the log keeps its content unset.
func LogMessagesFromText(text string) []*common.Message {
	if text == "" {
		return nil
	}
	return []*common.Message{common.NewMessage(text)}
}

// LogOtherFromMap carries a legacy flat metadata map into the structured log
// payload as public fields, preserving what the console used to read.
// LogOtherFromMap adapts the map-based log builders to LogOther: the reserved
// admin/root/audit sections keep their visibility instead of being dropped as
// public fields.
func LogOtherFromMap(values map[string]any) *model.LogOther {
	other := model.NewLogOther()
	public := make(map[string]any, len(values))
	for key, value := range values {
		switch key {
		case "admin_info":
			if section, ok := value.(map[string]any); ok {
				for field, fieldValue := range section {
					other.SetAdmin(field, fieldValue)
				}
				continue
			}
		case "root_info":
			if section, ok := value.(map[string]any); ok {
				for field, fieldValue := range section {
					other.SetRoot(field, fieldValue)
				}
				continue
			}
		case "audit_info":
			if section, ok := value.(map[string]any); ok {
				for field, fieldValue := range section {
					other.SetAudit(field, fieldValue)
				}
				continue
			}
		}
		public[key] = value
	}
	other.MergePublic(public)
	return other
}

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
func LogOtherFromMap(values map[string]any) *model.LogOther {
	other := model.NewLogOther()
	other.MergePublic(values)
	return other
}

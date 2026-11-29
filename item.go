package access

import "webtyp.com/model"

// Item formats a role row with its database palette colour.
func (m *RoleRecord) Item() model.Item {
	return model.Item{ID: m.Id, Label: m.Name, Description: m.Code, Tone: m.Tone}
}

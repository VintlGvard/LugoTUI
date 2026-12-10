package core

type TreeItemSpec struct {
	ID, Text, Icon string
	Expanded, Lazy bool
	Children       []TreeItemSpec
}

func (item TreeItemSpec) fields() map[string]any {
	m := map[string]any{"id": item.ID, "text": item.Text}
	if item.Icon != "" {
		m["icon"] = item.Icon
	}
	if item.Expanded {
		m["expanded"] = true
	}
	if item.Lazy {
		m["lazy"] = true
	}
	if len(item.Children) > 0 {
		m["children"] = item.Children
	}
	return m
}

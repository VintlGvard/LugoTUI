package core

type ListItem struct {
	ID, Text, Description, Detail, Group string
	SearchTerms                          []string
	Disabled                             bool
	Boost                                float64
	Value                                any
}

func (it ListItem) fields() map[string]any {
	m := map[string]any{"text": it.Text}
	for key, value := range map[string]string{"id": it.ID, "description": it.Description, "detail": it.Detail, "group": it.Group} {
		if value != "" {
			m[key] = value
		}
	}
	if len(it.SearchTerms) > 0 {
		m["search_terms"] = it.SearchTerms
	}
	if it.Disabled {
		m["disabled"] = true
	}
	if it.Boost != 0 {
		m["boost"] = it.Boost
	}
	if it.Value != nil {
		m["value"] = it.Value
	}
	return m
}

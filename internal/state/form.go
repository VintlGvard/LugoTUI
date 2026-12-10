package state

type FormInput struct {
	ID, Bind, Kind, Rule, Message string
	Value                         any
	Required, Masked              bool
}

func FormScalar(value any) any {
	switch value.(type) {
	case bool, string:
		return value
	default:
		return nil
	}
}

type FormReport struct {
	Inputs  []FormInput
	Errors  map[string]string
	Summary string
}

type FormRequest struct {
	Ticket   string
	Revision uint64
	Inputs   []FormInput
}

type FormState struct {
	Report  *FormReport
	Request *FormRequest
}

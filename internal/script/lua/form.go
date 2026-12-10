package lua

import glua "github.com/yuin/gopher-lua"

func registerFormBindings(L *glua.LState, ui *glua.LTable, host Host, checkWritable func(*glua.LState)) {
	L.SetField(ui, "begin_form_validation", L.NewFunction(func(L *glua.LState) int {
		checkWritable(L)
		id := L.CheckString(1)
		if host.BeginFormValidation == nil {
			L.RaiseError("form validation is unavailable")
			return 0
		}
		ticket, err := host.BeginFormValidation(id)
		if err != nil {
			L.RaiseError("%s", err)
			return 0
		}
		L.Push(glua.LString(ticket))
		return 1
	}))
	L.SetField(ui, "apply_form_validation", L.NewFunction(func(L *glua.LState) int {
		checkWritable(L)
		id, ticket := L.CheckString(1), L.CheckString(2)
		if host.ApplyFormValidation == nil {
			L.RaiseError("form validation is unavailable")
			return 0
		}
		value, err := LuaPlainBudget(L.CheckTable(3), 0, &Budget{})
		if err != nil {
			L.RaiseError("invalid form validation messages: %s", err)
			return 0
		}
		fields, ok := value.(map[string]any)
		if !ok {
			L.RaiseError("form validation messages must map field IDs to strings")
			return 0
		}
		messages := make(map[string]string, len(fields))
		for id, value := range fields {
			message, ok := value.(string)
			if !ok {
				L.RaiseError("form validation messages must be strings")
				return 0
			}
			messages[id] = message
		}
		applied, err := host.ApplyFormValidation(id, ticket, messages)
		if err != nil {
			L.RaiseError("%s", err)
			return 0
		}
		L.Push(glua.LBool(applied))
		return 1
	}))
}

local ui = require("ui")

local function show(id, visible)
    ui.patch(id, {hidden = not visible})
end

local profile = ui.dialog {
    id = "profile", title = "Profile", width = 32, height = 11,
    hidden = true, on_close = "close_profile",
    body = ui.form {
        id = "profile_form", on_submit = "save_profile", on_cancel = "close_profile",
        ui.input {id = "name", bind = "name", placeholder = "Display name", required = true},
        ui.text {field_error = "name"},
        ui.text {form_summary = true},
        ui.row {
            ui.button {id = "save", text = "Save", form_action = "submit", auto_focus = true},
            ui.button {id = "cancel", text = "Cancel", form_action = "cancel"},
        },
    },
}

return {
    view = ui.column {
        keymap = {F2 = "open_palette", F3 = "open_profile"},
        ui.text {text = "F2 Commands | Enter Send"},
        ui.textarea {id = "draft", bind = "draft", placeholder = "Draft", height = 3,
            auto_focus = true, submit_on_enter = true, on_submit = "send"},
        ui.text {id = "status", bind = "status"},
        ui.command_palette {
            id = "commands", hidden = true, on_close = "close_palette",
            keys = {
                ui.key {keys = {"F3"}, action = "open_profile", help = "Edit profile", category = "Account"},
                ui.key {keys = {"F4"}, action = "archive", help = "Archive draft", category = "Drafts", enabled = false},
            },
        },
        profile,
    },
    actions = {
        open_palette = function() show("commands", true) end,
        close_palette = function() show("commands", false) end,
        open_profile = function()
            show("commands", false)
            show("profile", true)
        end,
        close_profile = function() show("profile", false) end,
        save_profile = function()
            ui.set("status", "Profile saved")
            show("profile", false)
        end,
        send = function() ui.set("status", "Draft submitted") end,
    },
}

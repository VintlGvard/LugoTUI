local ui = require("ui")

local deck = "#132331"
local elevated = "#204254"

return {
    styles = {
        deck_title = {fg = "#90d6c9", bold = true},
        deck_status = {fg = "#9cabb9"},
    },
    header = function()
        return ui.row {
            height = 1, gap = 2, bg = deck,
            ui.text {text = "HARBOR LOG", style = "deck_title", grow = 1},
            ui.badge {text = "PIER 07", severity = "info"},
            ui.button {id = "commands", text = "F2 Commands", on_click = "open_palette",
                       button_style = "plain", hover_bg = elevated},
        }
    end,
    status = function()
        return ui.text {id = "status", bind = "status", height = 1, wrap = "none", style = "deck_status"}
    end,
    hint = function()
        return ui.tooltip {id = "command-hint", anchor = {target = "commands"}, text = "Search local actions"}
    end,
}

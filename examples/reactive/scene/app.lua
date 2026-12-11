local ui = require("ui")
local appearance = require("appearance")

---@type Lugo.ReactiveApp
local app = {
  api_version = 1,
  theme = appearance.theme,
  styles = appearance.styles,
  watch = {
    saved = function(_, value)
      ui.set("status", "Saved: " .. tostring(value))
    end,
  },
  render = function(state)
    local width = ui.viewport_size()
    return ui.column {
      id = "app", padding = 1, gap = 1,
      ui.memo("heading." .. width, function()
        return ui.text{ id = "heading", text = "Draft at " .. width .. " cells", style = "card" }
      end),
      ui.text{ id = "status", text = tostring(state.status or "Ready") },
      ui.memo("editor", function() return ui.slot("editor") end),
    }
  end,
}

return app

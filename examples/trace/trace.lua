local ui = require("ui")
local details = false
local samples = {
  20, 45, 37, 21, 64, 82, 50, 27, 38, 42, 67, 140,
  250, 318, 308, 192, 230, 92, 40, 32, 63, 25, 82, 41,
  31, 52, 126, 201, 82, 63, 39, 93, 52, 61, 43, 35,
}

local trace = ui.column {
  ui.text { text = "GET /orders                  318 ms", bold = true },
  ui.sparkline { values = samples, fg = "#ff946d", height = 1 },
  ui.text { text = "12:04:00                   12:04:35" },
}
if details then
  trace = ui.bar_chart {
    values = { 24, 246, 48 },
    labels = { "Queue", "Database", "Encode" },
    fg = "#ff946d", height = 3,
  }
end

return {
  api_version = 1,
  view = ui.column {
    padding = 1, gap = 1,
    ui.panel {
      title = details and " Breakdown (ms) " or " Request latency ",
      height = 7, padding = 1, trace,
    },
    ui.panel { title = " Note ", height = 3, ui.slot("note") },
  },
}

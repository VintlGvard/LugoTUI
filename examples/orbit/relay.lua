local ui = require("ui")
return {
  api_version = 1,
  view = ui.column {
    ui.text { text = "Saturn / orbit 07" },
    ui.slot("planet", {grow = 1}),
    ui.slot("log"),
  },
}

local ui = require("ui")
return {
  api_version = 1,
  view = ui.column {
    ui.text { text = "Draft" },
    ui.input { id = "note", bind = "note", placeholder = "Type here" },
  },
}

local ui = require("ui")
local chrome = require("chrome")

return {
    api_version = 1,
    styles = chrome.styles,
    view = ui.column {
        id = "harbor",
        chrome.header(),
        ui.slot("workspace", {grow = 1}),
        chrome.status(),
        chrome.hint(),
    },
}

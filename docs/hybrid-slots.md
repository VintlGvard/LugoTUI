# Go/Lua slots

Use a slot when Lua owns the layout but a trusted Go host supplies part of the view. A slot can contain a standard Go widget, a group of widgets, or a custom canvas. It is not a second application: Lua and Go share the model, focus, overlays, event loop and cell buffer.

```lua
return {
  view = ui.column {
    ui.text { bind = "status" },
    ui.slot("toolbar", { width = 24, padding = 1 }),
  },
}
```

```go
err := lugo.RunSource(source, lugo.WithSlot("toolbar", func(rt *lugo.Runtime) *lugo.Node {
	return lugo.Button("Refresh").SetID("refresh").OnClickErr(func() error {
		return rt.Set("status", "Refreshed")
	})
}))
```

`WithSlot` is available from the root package and `tui`. Use it with `RunSource`, `RunApp`, or a Lua-backed `Program`. Run the complete [example](../examples/hybrid_slot/main.go) with `go run ./examples/hybrid_slot`. A standalone CLI or OS-sandboxed program cannot supply Go factories.

- Use 1–123 ASCII letters, digits, underscores or hyphens for the name. The wrapper ID is always `slot.<name>`, independent of its position. Lua can only set the [slot layout properties](component-schema.md); it cannot supply children, an ID, or a callback on that wrapper. Each slot name may appear only once in the mounted tree. Repeated `WithSlot` options for the same name follow option order: the last registration wins.
- The factory builds one Go subtree on mount. It may read the model and viewport and attach callbacks, but it must not mutate the runtime. Returning `nil`, a panic, an unknown slot or a duplicate ID rejects the candidate tree. Go children count toward the same node and depth limits as Lua children. IDs you assign explicitly must be unique across both languages; generated Go IDs are scoped under the wrapper.
- Moving a slot in a `ui.replace` preserves its Go subtree, widget state and eligible focus without rerunning the factory. Use binding or explicitly patch a Go widget by ID to change it; reading the model in a factory does not make the factory reactive. After a successful mount, Lua can target child IDs in subsequent actions. Removing a slot drops its widget state and inline handlers; remounting starts with fresh widget state and the current shared model.
- The existing reload path builds factories against the candidate runtime, not the outgoing runtime. On success it restores compatible widget state by ID and type, with fresh Go callbacks; on failure the running view and VM stay in place. In-place unmount uses the normal blur lifecycle. A removed slot's old Go closure is not re-invoked against a different runtime after reload.
- Inline Go actions share the framework transaction: a returned error rolls back staged model, tree, focus and host events. A host should use staged effects for work that must wait for commit; arbitrary Go side effects, raw-input and paint callbacks are not rolled back. `__inline:` names are internal to the runtime; use named actions for cross-language routing. IPC v1 can inspect a mounted slot and patch layout but cannot declare new slots.

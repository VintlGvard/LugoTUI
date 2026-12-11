package widgets

import (
	"cmp"
	"errors"
	"fmt"
	"iter"
	"maps"
	"slices"
	"strings"

	"github.com/VintlGvard/LugoTUI/internal/core"
	"github.com/VintlGvard/LugoTUI/internal/terminal"
	"github.com/gdamore/tcell/v2"
)

type Node struct {
	Type, ID      string
	Props         map[string]any
	Children      []*Node
	Rect, Clip    core.Rect
	InlineActions map[string]any
	CustomPaint   func(terminal.Canvas)
	RawKey        func(e *tcell.EventKey) bool
	RawMouse      func(e core.MouseEvent) bool
	PasteFn       func(text string) bool
	Cache         core.Instance
}

type Operation struct {
	ID      string
	Props   map[string]any
	Tree    *Node
	Replace bool
	Err     error
	Source  core.SourceLocation
}

func NodeFromCore(src *core.Node) *Node {
	if src == nil {
		return nil
	}
	n := &Node{
		Type:          src.Type,
		ID:            src.ID,
		Props:         src.Props,
		Rect:          src.Rect,
		Clip:          src.Clip,
		InlineActions: src.InlineActions,
		PasteFn:       src.PasteFn,
	}
	if n.Props == nil {
		n.Props = map[string]any{}
	}
	for _, c := range src.Children {
		n.Children = append(n.Children, NodeFromCore(c))
	}
	CompleteSelect(n)
	return n
}

func Str(n *Node, key, fallback string) string {
	if n == nil {
		return fallback
	}
	return core.StrMap(n.Props, key, fallback)
}

func Num(n *Node, key string, fallback float64) float64 {
	if n == nil {
		return fallback
	}
	return core.NumMap(n.Props, key, fallback)
}

func Flag(n *Node, key string) bool {
	if n == nil {
		return false
	}
	if (key == "filterable" || key == "always_filter") && n.Cache.PopupOwner != "" {
		return n.Cache.PopupFilter
	}
	return core.FlagMap(n.Props, key)
}

func Focusable(n *Node) bool {
	if n == nil || n.Cache.AnchorUnresolved || n.Cache.LayoutInactive {
		return false
	}
	return core.IsFocusableKind(n.Type, n.Props, n.RawKey != nil, n.PasteFn != nil)
}

func PropSides(n *Node, base string) core.Sides {
	if n == nil {
		return core.Sides{}
	}
	return core.PropSidesMap(n.Props, base)
}

func NodeBorderSides(n *Node) core.BorderSides {
	if n == nil {
		return core.BorderSides{}
	}
	return core.BorderSidesFromProps(n.Type, n.Props)
}

func ContentRect(n *Node) core.Rect {
	if n == nil {
		return core.Rect{}
	}
	return core.ContentRect(n.Rect, n.Type, n.Props)
}

func ChildViewport(n *Node) core.Rect {
	rect := ContentRect(n)
	if n.Cache.Scrollbar {
		rect.W = max(0, rect.W-1)
	}
	return rect
}

func ScrollTarget(n *Node) bool {
	return n != nil && (n.Type == "scroll" || n.Type == "viewport" || n.Type == "virtual_list")
}

func (n *Node) StickyBottom(v bool) *Node    { return n.Prop("sticky_bottom", v) }
func (n *Node) DiffMode(mode string) *Node   { return n.Prop("diff_mode", mode) }
func (n *Node) CollapseContext(v bool) *Node { return n.Prop("collapse_context", v) }
func (n *Node) ShowScrollbar(v bool) *Node   { return n.Prop("show_scrollbar", v) }
func (n *Node) ScrollX(x int) *Node          { return n.Prop("scroll_x", x) }
func (n *Node) OverflowX(v bool) *Node       { return n.Prop("overflow_x", v) }

func FindNode(root *Node, id string) *Node {
	if root == nil || id == "" {
		return nil
	}
	if root.ID == id {
		return root
	}
	for _, c := range root.Children {
		if found := FindNode(c, id); found != nil {
			return found
		}
	}
	return nil
}

func CheckTreeShape(root *Node) error {
	_, err := CheckTreeBudget(root, 0, core.MaxNodes)
	return err
}

func CheckTreeBudget(root *Node, depth, maxNodes int) (int, error) {
	count := 0
	var walk func(*Node, int) error
	walk = func(n *Node, depth int) error {
		if n == nil {
			return errors.New("nil node")
		}
		count++
		if count > maxNodes || depth > core.MaxDepth {
			return errors.New("tree exceeds limits")
		}
		for _, child := range n.Children {
			if err := walk(child, depth+1); err != nil {
				return err
			}
		}
		return nil
	}
	err := walk(root, depth)
	return count, err
}

func CloneNode(n *Node) *Node {
	if n == nil {
		return nil
	}
	c := *n
	c.Cache.ResetLineCache()
	c.Cache.InvalidateLayoutDigest()
	c.Props = core.CloneProps(n.Props)
	c.InlineActions = maps.Clone(n.InlineActions)
	c.Children = make([]*Node, len(n.Children))
	for i, ch := range n.Children {
		c.Children[i] = CloneNode(ch)
	}
	CompleteSelect(&c)
	return &c
}

func SortedChildren(n *Node) []*Node {
	if n == nil {
		return nil
	}
	compare := func(a, b *Node) int {
		return cmp.Compare(Num(a, "z_index", 0), Num(b, "z_index", 0))
	}
	if slices.IsSortedFunc(n.Children, compare) {
		return n.Children
	}
	children := slices.Clone(n.Children)
	slices.SortStableFunc(children, compare)
	return children
}

func Ordered(n *Node) iter.Seq[*Node] {
	return func(yield func(*Node) bool) {
		if n == nil {
			return
		}
		var walk func(*Node) bool
		walk = func(n *Node) bool {
			if n == nil {
				return true
			}
			if !yield(n) {
				return false
			}
			for _, child := range n.Children {
				if !walk(child) {
					return false
				}
			}
			return true
		}
		walk(n)
	}
}

func VisibleNodes(n *Node) iter.Seq[*Node] {
	return func(yield func(*Node) bool) {
		if n == nil {
			return
		}
		var walk func(*Node) bool
		walk = func(n *Node) bool {
			if n == nil || Hidden(n) {
				return true
			}
			if !yield(n) {
				return false
			}
			for _, child := range SortedChildren(n) {
				if !walk(child) {
					return false
				}
			}
			return true
		}
		walk(n)
	}
}

func AutoAssignIDs(root *Node) {
	if root == nil {
		return
	}
	used := map[string]bool{}
	seenCollect := map[*Node]bool{}
	var collect func(*Node, int)
	collect = func(n *Node, depth int) {
		if n == nil || depth > core.MaxDepth || seenCollect[n] {
			return
		}
		seenCollect[n] = true
		if n.ID != "" {
			used[n.ID] = true
		}
		for _, c := range n.Children {
			collect(c, depth+1)
		}
	}
	collect(root, 0)
	AssignSubtreeIDs(root, "", used)
}

func AssignSubtreeIDs(root *Node, parentID string, used map[string]bool) {
	seenAssign := map[*Node]bool{}
	var assign func(*Node, string, int, int)
	assign = func(n *Node, parentID string, idx int, depth int) {
		if n == nil || depth > core.MaxDepth || seenAssign[n] {
			return
		}
		seenAssign[n] = true
		if n.Props == nil {
			n.Props = map[string]any{}
		}
		if n.ID == "" {
			n.ID = core.FormatGeneratedID(parentID, n.Type, n.Props, idx, used)
		}
		for i, c := range n.Children {
			assign(c, n.ID, i, depth+1)
		}
	}
	assign(root, parentID, 0, 0)
}

func ValidateTree(root *Node, validators ...func(*Node) error) (map[string]*Node, error) {
	ids := map[string]*Node{}
	count, total := 0, 0
	var walk func(*Node, int) error
	walk = func(n *Node, d int) error {
		if n == nil {
			return &core.NodeError{Err: errors.New("nil node")}
		}
		count++
		if count > core.MaxNodes || d > core.MaxDepth {
			return &core.NodeError{NodeID: n.ID, NodeType: n.Type, NodeRef: n, Err: errors.New("tree exceeds limits")}
		}
		if err := validateNode(n, ids, &total, validators...); err != nil {
			return err
		}
		for _, c := range n.Children {
			if e := walk(c, d+1); e != nil {
				return e
			}
		}
		return nil
	}
	err := walk(root, 0)
	SetErrorNodePath(root, err)
	return ids, err
}

func SetErrorNodePath(root *Node, err error) {
	var detail *core.NodeError
	if err == nil || !errors.As(err, &detail) || detail.Path != "" {
		return
	}
	node, _ := detail.NodeRef.(*Node)
	detail.Path = core.FormatNodePath(root, node, func(n *Node) []*Node { return n.Children }, func(n *Node) (string, string) {
		if Flag(n, "modal") {
			return "modal", n.ID
		}
		return n.Type, n.ID
	})
}

func ValidateNode(n *Node, textBytes *int, validators ...func(*Node) error) error {
	return validateNode(n, nil, textBytes, validators...)
}

func validateNode(n *Node, ids map[string]*Node, textBytes *int, validators ...func(*Node) error) (err error) {
	property := ""
	defer func() {
		var contextual *core.NodeError
		if err != nil && !errors.As(err, &contextual) {
			err = &core.NodeError{NodeID: n.ID, NodeType: n.Type, NodeRef: n, Property: property, Err: err}
		}
	}()
	if !core.IsKnownComponentType(n.Type) {
		return errors.New("unknown component")
	}
	if n.Type == core.SlotType {
		if err := ValidateSlotNode(n); err != nil {
			return err
		}
	}
	if n.Type == "select" && (len(n.Children) != 1 || !IsSelectPopup(n.Children[0])) {
		return errors.New("select does not accept authored children")
	}
	if n.Type == "split" {
		if err := ValidateSplit(n); err != nil {
			return err
		}
	}
	if n.Type == "toast" || n.Type == "toast_host" {
		if err := ValidateToastNode(n); err != nil {
			return err
		}
	}
	if n.Type == "tooltip" {
		if err := ValidateTooltip(n); err != nil {
			return err
		}
	}
	if len(n.ID) > core.MaxIDBytes {
		return errors.New("id exceeds 128 bytes")
	}
	if ids != nil && n.ID != "" {
		if ids[n.ID] != nil {
			return errors.New("duplicate id")
		}
		ids[n.ID] = n
	}
	if core.RequiresNodeID(n.Type, n.Props, Focusable(n)) && n.ID == "" {
		return fmt.Errorf("%s requires id", n.Type)
	}
	for key, value := range n.Props {
		property = key
		if err := core.ValidateProp(n.ID, property, value, textBytes); err != nil {
			return err
		}
	}
	property = ""
	if err := ValidateFormProps(n); err != nil {
		return err
	}
	for _, validate := range validators {
		if validate != nil {
			if err := validate(n); err != nil {
				return err
			}
		}
	}
	if *textBytes > core.MaxText {
		return errors.New("tree text exceeds 1 MiB")
	}
	return nil
}

func (n *Node) SetID(id string) *Node {
	n.ID = id
	return n
}

func (n *Node) Prop(key string, val any) *Node {
	if n.Props == nil {
		n.Props = make(map[string]any)
	}
	n.Props[key] = val
	return n
}

func (n *Node) PropsMap(props map[string]any) *Node {
	if n.Props == nil {
		n.Props = make(map[string]any, len(props))
	}
	maps.Copy(n.Props, props)
	return n
}

func (n *Node) Add(children ...*Node) *Node {
	for _, c := range children {
		if c != nil {
			n.Children = append(n.Children, c)
		}
	}
	return n
}

func (n *Node) When(cond bool, fn func(*Node)) *Node {
	if cond && fn != nil {
		fn(n)
	}
	return n
}

func (n *Node) Bind(key string) *Node               { return n.Prop("bind", key) }
func (n *Node) Source(key string) *Node             { return n.Prop("source", key) }
func (n *Node) Text(text string) *Node              { return n.Prop("text", text) }
func (n *Node) Textf(format string, a ...any) *Node { return n.Prop("text", fmt.Sprintf(format, a...)) }
func (n *Node) Title(title string) *Node            { return n.Prop("title", title) }
func (n *Node) Placeholder(p string) *Node          { return n.Prop("placeholder", p) }
func (n *Node) Width(w int) *Node                   { return n.Prop("width", w) }
func (n *Node) Height(h int) *Node                  { return n.Prop("height", h) }
func (n *Node) Size(w, h int) *Node                 { return n.Prop("width", w).Prop("height", h) }
func (n *Node) MinWidth(w int) *Node                { return n.Prop("min_width", w) }
func (n *Node) MinHeight(h int) *Node               { return n.Prop("min_height", h) }
func (n *Node) MaxWidth(w int) *Node                { return n.Prop("max_width", w) }
func (n *Node) MaxHeight(h int) *Node               { return n.Prop("max_height", h) }
func (n *Node) AlignSelf(align string) *Node        { return n.Prop("align_self", align) }
func (n *Node) AutoHeight(enable bool) *Node        { return n.Prop("auto_height", enable) }
func (n *Node) SubmitOnEnter(enable bool) *Node     { return n.Prop("submit_on_enter", enable) }
func (n *Node) Grow(g float64) *Node                { return n.Prop("grow", g) }
func (n *Node) Shrink(s float64) *Node              { return n.Prop("shrink", s) }
func (n *Node) Flex(g float64) *Node                { return n.Prop("grow", g) }
func (n *Node) Padding(p int) *Node                 { return n.Prop("padding", p) }
func (n *Node) Margin(m int) *Node                  { return n.Prop("margin", m) }
func (n *Node) Gap(g int) *Node                     { return n.Prop("gap", g) }
func (n *Node) GridColumns(tracks ...any) *Node     { return n.Prop("grid_columns", tracks) }
func (n *Node) GridRows(tracks ...any) *Node        { return n.Prop("grid_rows", tracks) }
func (n *Node) FlexWrap(enable bool) *Node          { return n.Prop("flex_wrap", enable) }

func (n *Node) EditorSpans(spans ...core.EditorSpan) *Node {
	return n.Prop("editor_spans", spans)
}

func (n *Node) Border(v ...any) *Node {
	if len(v) == 0 {
		return n.Prop("border", true)
	}
	switch val := v[0].(type) {
	case bool:
		return n.Prop("border", val)
	case string:
		return n.Prop("border", val)
	case core.BorderSides:
		return n.Prop("border", val)
	default:
		return n.Prop("border", true)
	}
}

func (n *Node) BorderStyle(style string) *Node { return n.Prop("border_style", style) }
func (n *Node) BorderSides(sides core.BorderSides) *Node {
	return n.Prop("border_sides", sides)
}
func (n *Node) setBorderSide(key string, v []bool) *Node {
	b := true
	if len(v) > 0 {
		b = v[0]
	}
	return n.Prop(key, b)
}

func (n *Node) BorderTop(v ...bool) *Node    { return n.setBorderSide("border_top", v) }
func (n *Node) BorderRight(v ...bool) *Node  { return n.setBorderSide("border_right", v) }
func (n *Node) BorderBottom(v ...bool) *Node { return n.setBorderSide("border_bottom", v) }
func (n *Node) BorderLeft(v ...bool) *Node   { return n.setBorderSide("border_left", v) }
func (n *Node) BorderFG(color string) *Node  { return n.Prop("border_fg", color) }
func (n *Node) BorderBG(color string) *Node  { return n.Prop("border_bg", color) }

func (n *Node) BorderColor(fg string, bg ...string) *Node {
	n.Prop("border_fg", fg)
	if len(bg) > 0 && bg[0] != "" {
		n.Prop("border_bg", bg[0])
	}
	return n
}

func (n *Node) BorderGlyphs(bg core.BorderGlyphs) *Node {
	return n.Prop("border", true).Prop("border_glyphs", bg)
}

func (n *Node) TitleFG(color string) *Node     { return n.Prop("title_fg", color) }
func (n *Node) ButtonStyle(style string) *Node { return n.Prop("button_style", style) }
func (n *Node) Plain() *Node                   { return n.ButtonStyle("plain") }
func (n *Node) Filled() *Node                  { return n.ButtonStyle("filled") }
func (n *Node) Chevrons() *Node                { return n.ButtonStyle("chevrons") }
func (n *Node) Parens() *Node                  { return n.ButtonStyle("parens") }
func (n *Node) Prefix(p string) *Node          { return n.Prop("prefix", p) }
func (n *Node) Suffix(s string) *Node          { return n.Prop("suffix", s) }
func (n *Node) CursorPrefix(cp string) *Node   { return n.Prop("cursor_prefix", cp) }
func (n *Node) SelectedFG(color string) *Node  { return n.Prop("selected_fg", color) }
func (n *Node) SelectedBG(color string) *Node  { return n.Prop("selected_bg", color) }
func (n *Node) HoverFG(color string) *Node     { return n.Prop("hover_fg", color) }
func (n *Node) HoverBG(color string) *Node     { return n.Prop("hover_bg", color) }

func (n *Node) SelectedBold(v ...bool) *Node {
	b := true
	if len(v) > 0 {
		b = v[0]
	}
	return n.Prop("selected_bold", b)
}

func (n *Node) Focusable(v ...bool) *Node {
	b := true
	if len(v) > 0 {
		b = v[0]
	}
	return n.Prop("focusable", b)
}

func (n *Node) OnPaint(paintFn func(c terminal.Canvas)) *Node {
	n.CustomPaint = paintFn
	return n
}

func (n *Node) OnRawKey(keyFn func(e *tcell.EventKey) bool) *Node {
	n.RawKey = keyFn
	return n
}

func (n *Node) OnPaste(pasteFn func(text string) bool) *Node {
	n.PasteFn = pasteFn
	return n
}

func (n *Node) FG(color string) *Node     { return n.Prop("fg", color) }
func (n *Node) BG(color string) *Node     { return n.Prop("bg", color) }
func (n *Node) Color(fg, bg string) *Node { return n.Prop("fg", fg).Prop("bg", bg) }
func (n *Node) Style(s core.Style) *Node  { return n.Prop("style", s) }
func (n *Node) Bold(v bool) *Node         { return n.Prop("bold", v) }
func (n *Node) Dim(v bool) *Node          { return n.Prop("dim", v) }
func (n *Node) Italic(v bool) *Node       { return n.Prop("italic", v) }
func (n *Node) Underline(v bool) *Node    { return n.Prop("underline", v) }
func (n *Node) UnderlineStyle(s core.UnderlineStyle) *Node {
	return n.Prop("underline_style", s)
}
func (n *Node) UnderlineColor(color string) *Node { return n.Prop("underline_color", color) }
func (n *Node) StrikeThrough(v bool) *Node        { return n.Prop("strikethrough", v) }
func (n *Node) Reverse(v bool) *Node              { return n.Prop("reverse", v) }
func (n *Node) URL(u string) *Node                { return n.Prop("url", u) }
func (n *Node) Align(align string) *Node          { return n.Prop("align", align) }
func (n *Node) Justify(justify string) *Node      { return n.Prop("justify", justify) }
func (n *Node) Hidden(v bool) *Node               { return n.Prop("hidden", v) }
func (n *Node) Disabled(v bool) *Node             { return n.Prop("disabled", v) }
func (n *Node) Modal(v bool) *Node                { return n.Prop("modal", v) }
func (n *Node) Backdrop(mode string) *Node        { return n.Prop("backdrop", mode) }
func (n *Node) CloseOnEsc(v bool) *Node           { return n.Prop("close_on_esc", v) }
func (n *Node) CloseOnBackdrop(v bool) *Node      { return n.Prop("close_on_backdrop", v) }
func (n *Node) GuardActivation(v bool) *Node      { return n.Prop("guard_activation", v) }
func (n *Node) ArmDelay(ms int) *Node             { return n.Prop("arm_delay", ms) }
func (n *Node) Layer(layer core.Layer) *Node      { return n.Prop("layer", string(layer)) }
func (n *Node) Portal(v bool) *Node               { return n.Prop("portal", v) }
func (n *Node) ZIndex(z int) *Node                { return n.Prop("z_index", z) }
func (n *Node) Top(v int) *Node                   { return n.Prop("top", v) }
func (n *Node) Right(v int) *Node                 { return n.Prop("right", v) }
func (n *Node) Bottom(v int) *Node                { return n.Prop("bottom", v) }
func (n *Node) Left(v int) *Node                  { return n.Prop("left", v) }

func (n *Node) Wrap(enabled bool) *Node {
	if enabled {
		return n.Prop("wrap", "word")
	}
	return n.Prop("wrap", "none")
}

func (n *Node) WrapMode(mode string) *Node  { return n.Prop("wrap", mode) }
func (n *Node) WordWrap(enabled bool) *Node { return n.Wrap(enabled) }

func (n *Node) Absolute(left, top int) *Node {
	return n.Prop("position", "absolute").Prop("left", left).Prop("top", top)
}

func (n *Node) Inset(top, right, bottom, left int) *Node {
	return n.Prop("position", "absolute").Prop("top", top).Prop("right", right).Prop("bottom", bottom).Prop("left", left)
}

func (n *Node) Echo(mode string) *Node { return n.Prop("echo", mode) }

func (n *Node) Masked(v bool) *Node {
	if v {
		return n.Prop("echo", "password")
	}
	return n.Prop("echo", "normal")
}

func (n *Node) CharLimit(limit int) *Node              { return n.Prop("char_limit", limit) }
func (n *Node) MaxLength(limit int) *Node              { return n.Prop("char_limit", limit) }
func (n *Node) ValidationPattern(regex string) *Node   { return n.Prop("validation_pattern", regex) }
func (n *Node) Filterable(v bool) *Node                { return n.Prop("filterable", v) }
func (n *Node) AlwaysFilter(v bool) *Node              { return n.Prop("always_filter", v) }
func (n *Node) Loading(v bool) *Node                   { return n.Prop("loading", v) }
func (n *Node) EmptyText(text string) *Node            { return n.Prop("empty_text", text) }
func (n *Node) ErrorText(text string) *Node            { return n.Prop("error_text", text) }
func (n *Node) ListItems(items ...core.ListItem) *Node { return n.Prop("items", items) }
func (n *Node) MultiSelect(v bool) *Node               { return n.Prop("multi_select", v) }
func (n *Node) Sortable(v bool) *Node                  { return n.Prop("sortable", v) }
func (n *Node) SortColumn(column int) *Node            { return n.Prop("sort_column", column) }
func (n *Node) SortDesc(v bool) *Node                  { return n.Prop("sort_desc", v) }

func (n *Node) TableColumns(columns ...TableColumnSpec) *Node {
	values := make([]any, len(columns))
	for i, column := range columns {
		width := column.Width
		if width == nil {
			width = "auto"
		}
		fields := map[string]any{"title": column.Title, "width": width}
		if column.Align != "" {
			fields["align"] = column.Align
		}
		values[i] = fields
	}
	return n.Prop("columns", values)
}

func (n *Node) TableRows(rows ...core.TableRow) *Node { return n.Prop("rows", rows) }

func (n *Node) TreeItems(items ...core.TreeItemSpec) *Node { return n.Prop("items", items) }
func (n *Node) ItemHeight(h int) *Node                     { return n.Prop("item_height", h) }
func (n *Node) ShowIcons(v bool) *Node                     { return n.Prop("show_icons", v) }
func (n *Node) ShowHidden(v bool) *Node                    { return n.Prop("show_hidden", v) }
func (n *Node) CurrentDir(dir string) *Node                { return n.Prop("current_dir", dir) }
func (n *Node) NavUp(id string) *Node                      { return n.Prop("nav_up", id) }
func (n *Node) NavDown(id string) *Node                    { return n.Prop("nav_down", id) }
func (n *Node) NavLeft(id string) *Node                    { return n.Prop("nav_left", id) }
func (n *Node) NavRight(id string) *Node                   { return n.Prop("nav_right", id) }

func (n *Node) Nav(up, down, left, right string) *Node {
	if up != "" {
		n.Prop("nav_up", up)
	}
	if down != "" {
		n.Prop("nav_down", down)
	}
	if left != "" {
		n.Prop("nav_left", left)
	}
	if right != "" {
		n.Prop("nav_right", right)
	}
	return n
}

func (n *Node) Gradient(startColor, endColor string) *Node {
	return n.Prop("gradient", []any{startColor, endColor})
}

func (n *Node) OnClick(action string) *Node         { return n.Prop("on_click", action) }
func (n *Node) OnClose(action string) *Node         { return n.Prop("on_close", action) }
func (n *Node) OnBackdropClick(action string) *Node { return n.Prop("on_backdrop_click", action) }
func (n *Node) OnChange(action string) *Node        { return n.Prop("on_change", action) }
func (n *Node) OnSubmit(action string) *Node        { return n.Prop("on_submit", action) }
func (n *Node) OnSelect(action string) *Node        { return n.Prop("on_select", action) }
func (n *Node) OnHighlight(action string) *Node     { return n.Prop("on_highlight", action) }
func (n *Node) OnExpand(action string) *Node        { return n.Prop("on_expand", action) }
func (n *Node) OnNavigate(action string) *Node      { return n.Prop("on_navigate", action) }
func (n *Node) OnTimeout(action string) *Node       { return n.Prop("on_timeout", action) }
func (n *Node) OnKey(action string) *Node           { return n.Prop("on_key", action) }
func (n *Node) OnMouse(action string) *Node         { return n.Prop("on_mouse", action) }
func (n *Node) OnHover(action string) *Node         { return n.Prop("on_hover", action) }
func (n *Node) OnLeave(action string) *Node         { return n.Prop("on_leave", action) }

func (n *Node) SetInlineAction(prop string, fn any) *Node {
	if fn == nil {
		return n
	}
	if n.InlineActions == nil {
		n.InlineActions = make(map[string]any)
	}
	n.InlineActions[prop] = fn
	return n
}

func (n *Node) OnClickFunc(fn any) *Node { return n.SetInlineAction("on_click", fn) }

func (n *Node) OnCloseFunc(fn any) *Node { return n.SetInlineAction("on_close", fn) }

func (n *Node) AutoFocus(v ...bool) *Node        { return n.Prop("auto_focus", len(v) == 0 || v[0]) }
func (n *Node) OnFocus(action string) *Node      { return n.Prop("on_focus", action) }
func (n *Node) OnBlur(action string) *Node       { return n.Prop("on_blur", action) }
func (n *Node) OnFocusFunc(fn any) *Node         { return n.SetInlineAction("on_focus", fn) }
func (n *Node) OnBlurFunc(fn any) *Node          { return n.SetInlineAction("on_blur", fn) }
func (n *Node) OnFocusErr(fn func() error) *Node { return n.OnFocusFunc(fn) }
func (n *Node) OnBlurErr(fn func() error) *Node  { return n.OnBlurFunc(fn) }
func (n *Node) OnFocusDo(fn func()) *Node {
	if fn == nil {
		return n
	}
	return n.OnFocusErr(func() error { fn(); return nil })
}
func (n *Node) OnBlurDo(fn func()) *Node {
	if fn == nil {
		return n
	}
	return n.OnBlurErr(func() error { fn(); return nil })
}

func (n *Node) OnBackdropClickDo(fn func()) *Node {
	if fn == nil {
		return n
	}
	return n.OnBackdropClickErr(func() error { fn(); return nil })
}

func (n *Node) OnBackdropClickErr(fn func() error) *Node { return n.OnBackdropClickFunc(fn) }
func (n *Node) OnBackdropClickFunc(fn any) *Node         { return n.SetInlineAction("on_backdrop_click", fn) }

func (n *Node) OnCloseDo(fn func()) *Node {
	if fn == nil {
		return n
	}
	return n.SetInlineAction("on_close", func() error {
		fn()
		return nil
	})
}

func (n *Node) OnCloseErr(fn func() error) *Node {
	if fn == nil {
		return n
	}
	return n.SetInlineAction("on_close", fn)
}

func (n *Node) OnClickDo(fn func()) *Node {
	if fn == nil {
		return n
	}
	return n.SetInlineAction("on_click", func() error {
		fn()
		return nil
	})
}

func (n *Node) OnClickErr(fn func() error) *Node {
	if fn == nil {
		return n
	}
	return n.SetInlineAction("on_click", fn)
}

func (n *Node) OnChangeFunc(fn any) *Node { return n.SetInlineAction("on_change", fn) }

func (n *Node) OnChangeText(fn func(value string)) *Node {
	if fn == nil {
		return n
	}
	return n.SetInlineAction("on_change", func(payload map[string]any) error {
		fn(core.ExtractPayloadText(payload))
		return nil
	})
}

func (n *Node) OnChangeTextErr(fn func(value string) error) *Node {
	if fn == nil {
		return n
	}
	return n.SetInlineAction("on_change", func(payload map[string]any) error {
		return fn(core.ExtractPayloadText(payload))
	})
}

func (n *Node) OnSubmitFunc(fn any) *Node { return n.SetInlineAction("on_submit", fn) }

func (n *Node) OnSubmitText(fn func(value string)) *Node {
	if fn == nil {
		return n
	}
	return n.SetInlineAction("on_submit", func(payload map[string]any) error {
		fn(core.ExtractPayloadText(payload))
		return nil
	})
}

func (n *Node) OnSubmitTextErr(fn func(value string) error) *Node {
	if fn == nil {
		return n
	}
	return n.SetInlineAction("on_submit", func(payload map[string]any) error {
		return fn(core.ExtractPayloadText(payload))
	})
}

func (n *Node) OnSelectFunc(fn any) *Node { return n.SetInlineAction("on_select", fn) }

func (n *Node) OnHighlightFunc(fn any) *Node { return n.SetInlineAction("on_highlight", fn) }

func (n *Node) OnHighlightItem(fn func(index int, value any)) *Node {
	return n.onItem("on_highlight", fn)
}

func (n *Node) OnHighlightItemErr(fn func(index int, value any) error) *Node {
	return n.onItemErr("on_highlight", fn)
}

func (n *Node) OnExpandFunc(fn any) *Node { return n.SetInlineAction("on_expand", fn) }

func (n *Node) OnExpandItem(fn func(index int, value any)) *Node {
	return n.onItem("on_expand", fn)
}

func (n *Node) OnExpandItemErr(fn func(index int, value any) error) *Node {
	return n.onItemErr("on_expand", fn)
}

func (n *Node) OnSelectItem(fn func(index int, value any)) *Node {
	return n.onItem("on_select", fn)
}

func (n *Node) onItem(action string, fn func(index int, value any)) *Node {
	if fn == nil {
		return n
	}
	return n.onItemErr(action, func(index int, value any) error {
		fn(index, value)
		return nil
	})
}

func (n *Node) OnSelectItemErr(fn func(index int, value any) error) *Node {
	return n.onItemErr("on_select", fn)
}

func (n *Node) onItemErr(action string, fn func(index int, value any) error) *Node {
	if fn == nil {
		return n
	}
	return n.SetInlineAction(action, func(payload map[string]any) error {
		idx, val := core.ExtractPayloadIndexAndValue(payload)
		return fn(idx, val)
	})
}

func (n *Node) OnNavigateFunc(fn any) *Node { return n.SetInlineAction("on_navigate", fn) }
func (n *Node) OnTimeoutFunc(fn any) *Node  { return n.SetInlineAction("on_timeout", fn) }

func (n *Node) OnTimeoutDo(fn func()) *Node {
	if fn == nil {
		return n
	}
	return n.SetInlineAction("on_timeout", func() error {
		fn()
		return nil
	})
}

func (n *Node) OnKeyFunc(fn any) *Node   { return n.SetInlineAction("on_key", fn) }
func (n *Node) OnMouseFunc(fn any) *Node { return n.SetInlineAction("on_mouse", fn) }

func (n *Node) OnRawMouse(fn func(core.MouseEvent) bool) *Node {
	if n != nil {
		n.RawMouse = fn
	}
	return n
}

func (n *Node) OnHoverFunc(fn any) *Node { return n.SetInlineAction("on_hover", fn) }

func (n *Node) OnHoverDo(fn func()) *Node {
	if fn == nil {
		return n
	}
	return n.SetInlineAction("on_hover", func() error {
		fn()
		return nil
	})
}

func (n *Node) OnLeaveFunc(fn any) *Node { return n.SetInlineAction("on_leave", fn) }

func (n *Node) OnLeaveDo(fn func()) *Node {
	if fn == nil {
		return n
	}
	return n.SetInlineAction("on_leave", func() error {
		fn()
		return nil
	})
}

func (n *Node) Key(key, action string) *Node {
	if n.Props == nil {
		n.Props = make(map[string]any)
	}
	km, ok := n.Props["keymap"].(map[string]any)
	if !ok || km == nil {
		km = make(map[string]any)
		n.Props["keymap"] = km
	}
	km[key] = action
	return n
}

func (n *Node) KeyFunc(key string, fn any) *Node { return n.SetInlineAction("keymap:"+key, fn) }

func (n *Node) KeyDo(key string, fn func()) *Node {
	if fn == nil {
		return n
	}
	return n.SetInlineAction("keymap:"+key, func() error {
		fn()
		return nil
	})
}

func (n *Node) KeyErr(key string, fn func() error) *Node {
	if fn == nil {
		return n
	}
	return n.SetInlineAction("keymap:"+key, fn)
}

func (n *Node) Keymap(bindings map[string]string) *Node {
	for k, act := range bindings {
		n.Key(k, act)
	}
	return n
}

func (n *Node) Items(items ...string) *Node {
	arr := make([]any, len(items))
	for i, s := range items {
		arr[i] = s
	}
	return n.Prop("items", arr)
}

func (n *Node) Selected(idx int) *Node       { return n.Prop("selected", idx) }
func (n *Node) Running(v bool) *Node         { return n.Prop("running", v) }
func (n *Node) Percent(p float64) *Node      { return n.Prop("percent", p) }
func (n *Node) ShowPercentage(v bool) *Node  { return n.Prop("show_percentage", v) }
func (n *Node) ShowHeader(v bool) *Node      { return n.Prop("show_header", v) }
func (n *Node) ShowLineNumbers(v bool) *Node { return n.Prop("show_line_numbers", v) }

func (n *Node) HighlightLines(lines ...int) *Node {
	values := make([]any, len(lines))
	for i, line := range lines {
		values[i] = line
	}
	return n.Prop("highlight_lines", values)
}
func (n *Node) Selectable(v bool) *Node              { return n.Prop("selectable", v) }
func (n *Node) CopyOnSelect(v bool) *Node            { return n.Prop("copy_on_select", v) }
func (n *Node) SoftWrap(v bool) *Node                { return n.Prop("soft_wrap", v) }
func (n *Node) CursorStyle(s core.CursorStyle) *Node { return n.Prop("cursor_style", s) }
func (n *Node) Mode(mode string) *Node               { return n.Prop("mode", mode) }
func (n *Node) Preset(preset string) *Node           { return n.Prop("preset", preset) }
func (n *Node) Duration(ms int) *Node                { return n.Prop("duration", ms) }
func (n *Node) Interval(ms int) *Node                { return n.Prop("interval", ms) }

func (n *Node) Scope(scope string) *Node {
	if n == nil || scope == "" {
		return n
	}
	if n.ID != "" {
		n.ID = core.ScopedID(scope, n.ID)
	}
	for _, c := range n.Children {
		c.Scope(scope)
	}
	return n
}

func ScopedID(scope, key string) string {
	return core.ScopedID(scope, key)
}

func (n *Node) Page(page, perPage, total int) *Node {
	if perPage < 1 {
		perPage = 1
	}
	return n.Prop("page", page).Prop("per_page", perPage).Prop("total", total)
}

func IsSensitiveNode(n *Node) bool {
	if n == nil {
		return false
	}
	if Flag(n, "password") {
		return true
	}
	switch strings.ToLower(strings.TrimSpace(Str(n, "echo", ""))) {
	case "password", "none":
		return true
	default:
		return false
	}
}

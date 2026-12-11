package runtime

import (
	"errors"

	"github.com/VintlGvard/LugoTUI/internal/core"
)

type Viewport struct {
	Width, Height int
	Inline        bool
	InlineHeight  int
}

type viewportSize struct {
	w, h  int
	known bool
}

func (r *Runtime) configureViewport(config []Viewport) {
	if len(config) != 0 {
		v := config[0]
		r.Inline, r.InlineHeight = v.Inline, v.InlineHeight
		r.screenSize = viewportSize{max(0, v.Width), max(0, v.Height), true}
	}
}

func (r *Runtime) effectiveViewport(w, h int) (int, int) {
	if r.Inline && r.InlineHeight > 0 {
		h = min(h, r.InlineHeight)
	}
	return max(0, w), max(0, h)
}

func (r *Runtime) ViewportSize() (int, int) {
	if r.inRender {
		r.readsViewport = true
	}
	return r.effectiveViewport(r.screenSize.w, r.screenSize.h)
}

func (r *Runtime) Breakpoint() string {
	w, _ := r.ViewportSize()
	return core.ViewportBreakpoint(w)
}

func (r *Runtime) layoutViewport() (int, int) {
	if r.screenSize.known {
		return r.effectiveViewport(r.screenSize.w, r.screenSize.h)
	}
	return r.lastLayoutW, r.lastLayoutH
}

func (r *Runtime) Resize(w, h int) error {
	if r.isClosed() {
		return errors.New("runtime closed")
	}
	if r.inRender || r.inAction {
		return errors.New("resize is unavailable during a transaction or view render")
	}
	oldW, oldH := r.ViewportSize()
	wasKnown := r.screenSize.known
	r.screenSize = viewportSize{max(0, w), max(0, h), true}
	w, h = r.ViewportSize()
	changed := !wasKnown || w != oldW || h != oldH
	if !changed && r.layoutValid && r.lastLayoutW == w && r.lastLayoutH == h {
		return nil
	}
	return r.focusEvent(func() error {
		var err error
		if changed && r.readsViewport {
			switch {
			case r.luaRender != nil:
				err = r.transact(func() error { return nil }, nil)
			case r.ViewFunc != nil:
				err = r.commitView(r)
			}
		}
		if !r.LayoutAnchors(w, h) {
			r.placeLayout(w, h)
			r.ReconcileFocus()
		}
		return err
	})
}

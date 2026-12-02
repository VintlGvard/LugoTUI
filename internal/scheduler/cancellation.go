package scheduler

func (m *Manager) Cancel(id uint64) {
	if m == nil {
		return
	}
	if timer := m.timers[id]; timer != nil {
		timer.Stop()
		delete(m.timers, id)
	}
	if cancel := m.active[id]; cancel != nil {
		cancel()
		delete(m.active, id)
	}
	for name, namedID := range m.named {
		if namedID == id {
			delete(m.named, name)
			break
		}
	}
}

func (m *Manager) CancelNamed(name string) {
	if m == nil || name == "" {
		return
	}
	if id, ok := m.named[name]; ok {
		m.Cancel(id)
	}
}

func (m *Manager) Close() {
	if m == nil || m.closed {
		return
	}
	m.closed = true
	for id := range m.active {
		m.Cancel(id)
	}
	close(m.done)
}

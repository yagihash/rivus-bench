package main

type Follower interface {
	Refresh()
}

type Getter interface {
	Value() int
}

type Item struct {
	self      Getter
	held      int
	followers []Follower
}

func newItem(held int) *Item {
	it := &Item{held: held}
	it.self = it
	return it
}

func (it *Item) Follow(next Follower) { it.followers = append(it.followers, next) }

func (it *Item) Value() int { return it.held }

func (it *Item) Set(next int) {
	if next == it.self.Value() {
		return
	}
	it.held = next
	for _, follower := range it.followers {
		follower.Refresh()
	}
}

type Watch struct {
	from Getter
	show func(int)
	last *Item
}

func newWatch(from Getter, show func(int)) *Watch {
	return &Watch{from: from, show: show, last: newItem(from.Value())}
}

func (w *Watch) Refresh() {
	now := w.from.Value()
	if now == w.last.Value() {
		return
	}
	w.last.Set(now)
	w.show(now)
}

type s_Follower interface {
	Refresh()
}

type s_Getter interface {
	Value() string
}

type s_Item struct {
	self      s_Getter
	held      string
	followers []s_Follower
}

func s_newItem(held string) *s_Item {
	it := &s_Item{held: held}
	it.self = it
	return it
}

func (it *s_Item) Follow(next s_Follower) { it.followers = append(it.followers, next) }

func (it *s_Item) Value() string { return it.held }

func (it *s_Item) Set(next string) {
	if next == it.self.Value() {
		return
	}
	it.held = next
	for _, follower := range it.followers {
		follower.Refresh()
	}
}

type s_Watch struct {
	from s_Getter
	show func(string)
	last *s_Item
}

func s_newWatch(from s_Getter, show func(string)) *s_Watch {
	return &s_Watch{from: from, show: show, last: s_newItem(from.Value())}
}

func (w *s_Watch) Refresh() {
	now := w.from.Value()
	if now == w.last.Value() {
		return
	}
	w.last.Set(now)
	w.show(now)
}

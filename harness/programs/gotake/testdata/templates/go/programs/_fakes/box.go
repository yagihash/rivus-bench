package fakes

// Box is a one-slot store: a value goes in by Put and comes out by Get.
type Box struct{ v int }

func (b *Box) Put(v int) {
	b.v = v
}

func (b *Box) Get() int {
	return b.v
}

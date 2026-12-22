package main

type Part interface {
	Each(f func(Part))
	Walk(x int) int
}

type K0 struct {
	left   Part
	right  Part
	parent Part
	done   bool
}

func (k *K0) Each(f func(Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *K0) Walk(x int) int {
	if k.done {
		return x
	}
	k.done = true
	r := x + source(0)
	sink(0, r)
	k.Each(func(ch Part) { r = ch.Walk(r) })
	return r
}

func (k *K0) link(parts []Part) {
	k.left = parts[1]
	k.right = parts[2]
}

type K1 struct {
	left   Part
	right  Part
	parent Part
	done   bool
}

func (k *K1) Each(f func(Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *K1) Walk(x int) int {
	if k.done {
		return x
	}
	k.done = true
	r := x + 11
	sink(1, r)
	k.Each(func(ch Part) { r = ch.Walk(r) })
	return r
}

func (k *K1) link(parts []Part) {
	k.left = parts[3]
	k.right = parts[4]
	k.parent = parts[0]
}

type K2 struct {
	left   Part
	right  Part
	parent Part
	done   bool
}

func (k *K2) Each(f func(Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *K2) Walk(x int) int {
	if k.done {
		return x
	}
	k.done = true
	r := x + source(1)
	sink(2, r)
	k.Each(func(ch Part) { r = ch.Walk(r) })
	return r
}

func (k *K2) link(parts []Part) {
	k.left = parts[5]
	k.right = parts[6]
	k.parent = parts[0]
}

type K3 struct {
	left   Part
	right  Part
	parent Part
	done   bool
}

func (k *K3) Each(f func(Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *K3) Walk(x int) int {
	if k.done {
		return x
	}
	k.done = true
	r := x + 13
	sink(3, r)
	k.Each(func(ch Part) { r = ch.Walk(r) })
	return r
}

func (k *K3) link(parts []Part) {
	k.left = parts[7]
	k.right = parts[8]
	k.parent = parts[1]
}

type K4 struct {
	left   Part
	right  Part
	parent Part
	done   bool
}

func (k *K4) Each(f func(Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *K4) Walk(x int) int {
	if k.done {
		return x
	}
	k.done = true
	r := x + source(2)
	sink(4, r)
	k.Each(func(ch Part) { r = ch.Walk(r) })
	return r
}

func (k *K4) link(parts []Part) {
	k.left = parts[9]
	k.right = parts[10]
	k.parent = parts[1]
}

type K5 struct {
	left   Part
	right  Part
	parent Part
	done   bool
}

func (k *K5) Each(f func(Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *K5) Walk(x int) int {
	if k.done {
		return x
	}
	k.done = true
	r := x + 15
	sink(5, r)
	k.Each(func(ch Part) { r = ch.Walk(r) })
	return r
}

func (k *K5) link(parts []Part) {
	k.left = parts[11]
	k.right = parts[12]
	k.parent = parts[2]
}

type K6 struct {
	left   Part
	right  Part
	parent Part
	done   bool
}

func (k *K6) Each(f func(Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *K6) Walk(x int) int {
	if k.done {
		return x
	}
	k.done = true
	r := x + source(3)
	sink(6, r)
	k.Each(func(ch Part) { r = ch.Walk(r) })
	return r
}

func (k *K6) link(parts []Part) {
	k.left = parts[13]
	k.right = parts[14]
	k.parent = parts[2]
}

type K7 struct {
	left   Part
	right  Part
	parent Part
	done   bool
}

func (k *K7) Each(f func(Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *K7) Walk(x int) int {
	if k.done {
		return x
	}
	k.done = true
	r := x + 17
	sink(7, r)
	k.Each(func(ch Part) { r = ch.Walk(r) })
	return r
}

func (k *K7) link(parts []Part) {
	k.left = parts[15]
	k.right = parts[16]
	k.parent = parts[3]
}

type K8 struct {
	left   Part
	right  Part
	parent Part
	done   bool
}

func (k *K8) Each(f func(Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *K8) Walk(x int) int {
	if k.done {
		return x
	}
	k.done = true
	r := x + source(4)
	sink(8, r)
	k.Each(func(ch Part) { r = ch.Walk(r) })
	return r
}

func (k *K8) link(parts []Part) {
	k.left = parts[17]
	k.right = parts[18]
	k.parent = parts[3]
}

type K9 struct {
	left   Part
	right  Part
	parent Part
	done   bool
	spare  int
	own    int
}

func (k *K9) Each(f func(Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *K9) Walk(x int) int {
	if k.done {
		return x
	}
	k.done = true
	k.spare = source(5)
	r := x + 19
	sink(9, k.own)
	k.Each(func(ch Part) { r = ch.Walk(r) })
	return r
}

func (k *K9) link(parts []Part) {
	k.left = parts[19]
	k.right = parts[20]
	k.parent = parts[4]
}

type K10 struct {
	left   Part
	right  Part
	parent Part
	done   bool
}

func (k *K10) Each(f func(Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *K10) Walk(x int) int {
	if k.done {
		return x
	}
	k.done = true
	r := x + source(6)
	sink(10, r)
	k.Each(func(ch Part) { r = ch.Walk(r) })
	return r
}

func (k *K10) link(parts []Part) {
	k.left = parts[21]
	k.right = parts[22]
	k.parent = parts[4]
}

type K11 struct {
	left   Part
	right  Part
	parent Part
	done   bool
}

func (k *K11) Each(f func(Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *K11) Walk(x int) int {
	if k.done {
		return x
	}
	k.done = true
	r := x + 21
	sink(11, r)
	k.Each(func(ch Part) { r = ch.Walk(r) })
	return r
}

func (k *K11) link(parts []Part) {
	k.left = parts[23]
	k.right = parts[24]
	k.parent = parts[5]
}

type K12 struct {
	left   Part
	right  Part
	parent Part
	done   bool
}

func (k *K12) Each(f func(Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *K12) Walk(x int) int {
	if k.done {
		return x
	}
	k.done = true
	r := x + source(7)
	sink(12, r)
	k.Each(func(ch Part) { r = ch.Walk(r) })
	return r
}

func (k *K12) link(parts []Part) {
	k.parent = parts[5]
}

type K13 struct {
	left   Part
	right  Part
	parent Part
	done   bool
}

func (k *K13) Each(f func(Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *K13) Walk(x int) int {
	if k.done {
		return x
	}
	k.done = true
	r := x + 23
	sink(13, r)
	k.Each(func(ch Part) { r = ch.Walk(r) })
	return r
}

func (k *K13) link(parts []Part) {
	k.parent = parts[6]
}

type K14 struct {
	left   Part
	right  Part
	parent Part
	done   bool
}

func (k *K14) Each(f func(Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *K14) Walk(x int) int {
	if k.done {
		return x
	}
	k.done = true
	r := x + source(8)
	sink(14, r)
	k.Each(func(ch Part) { r = ch.Walk(r) })
	return r
}

func (k *K14) link(parts []Part) {
	k.parent = parts[6]
}

type K15 struct {
	left   Part
	right  Part
	parent Part
	done   bool
}

func (k *K15) Each(f func(Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *K15) Walk(x int) int {
	if k.done {
		return x
	}
	k.done = true
	r := x + 25
	sink(15, r)
	k.Each(func(ch Part) { r = ch.Walk(r) })
	return r
}

func (k *K15) link(parts []Part) {
	k.parent = parts[7]
}

type K16 struct {
	left   Part
	right  Part
	parent Part
	done   bool
}

func (k *K16) Each(f func(Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *K16) Walk(x int) int {
	if k.done {
		return x
	}
	k.done = true
	r := x + source(9)
	sink(16, r)
	k.Each(func(ch Part) { r = ch.Walk(r) })
	return r
}

func (k *K16) link(parts []Part) {
	k.parent = parts[7]
}

type K17 struct {
	left   Part
	right  Part
	parent Part
	done   bool
}

func (k *K17) Each(f func(Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *K17) Walk(x int) int {
	if k.done {
		return x
	}
	k.done = true
	r := x + 27
	sink(17, r)
	k.Each(func(ch Part) { r = ch.Walk(r) })
	return r
}

func (k *K17) link(parts []Part) {
	k.parent = parts[8]
}

type K18 struct {
	left   Part
	right  Part
	parent Part
	done   bool
}

func (k *K18) Each(f func(Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *K18) Walk(x int) int {
	if k.done {
		return x
	}
	k.done = true
	r := x + source(10)
	sink(18, r)
	k.Each(func(ch Part) { r = ch.Walk(r) })
	return r
}

func (k *K18) link(parts []Part) {
	k.parent = parts[8]
}

type K19 struct {
	left   Part
	right  Part
	parent Part
	done   bool
	spare  int
	own    int
}

func (k *K19) Each(f func(Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *K19) Walk(x int) int {
	if k.done {
		return x
	}
	k.done = true
	k.spare = source(11)
	r := x + 29
	sink(19, k.own)
	k.Each(func(ch Part) { r = ch.Walk(r) })
	return r
}

func (k *K19) link(parts []Part) {
	k.parent = parts[9]
}

type K20 struct {
	left   Part
	right  Part
	parent Part
	done   bool
}

func (k *K20) Each(f func(Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *K20) Walk(x int) int {
	if k.done {
		return x
	}
	k.done = true
	r := x + source(12)
	sink(20, r)
	k.Each(func(ch Part) { r = ch.Walk(r) })
	return r
}

func (k *K20) link(parts []Part) {
	k.parent = parts[9]
}

type K21 struct {
	left   Part
	right  Part
	parent Part
	done   bool
}

func (k *K21) Each(f func(Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *K21) Walk(x int) int {
	if k.done {
		return x
	}
	k.done = true
	r := x + 31
	sink(21, r)
	k.Each(func(ch Part) { r = ch.Walk(r) })
	return r
}

func (k *K21) link(parts []Part) {
	k.parent = parts[10]
}

type K22 struct {
	left   Part
	right  Part
	parent Part
	done   bool
}

func (k *K22) Each(f func(Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *K22) Walk(x int) int {
	if k.done {
		return x
	}
	k.done = true
	r := x + source(13)
	sink(22, r)
	k.Each(func(ch Part) { r = ch.Walk(r) })
	return r
}

func (k *K22) link(parts []Part) {
	k.parent = parts[10]
}

type K23 struct {
	left   Part
	right  Part
	parent Part
	done   bool
}

func (k *K23) Each(f func(Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *K23) Walk(x int) int {
	if k.done {
		return x
	}
	k.done = true
	r := x + 33
	sink(23, r)
	k.Each(func(ch Part) { r = ch.Walk(r) })
	return r
}

func (k *K23) link(parts []Part) {
	k.parent = parts[11]
}

type K24 struct {
	left   Part
	right  Part
	parent Part
	done   bool
	spare  int
	own    int
}

func (k *K24) Each(f func(Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *K24) Walk(x int) int {
	if k.done {
		return x
	}
	k.done = true
	k.spare = source(14)
	r := x + 34
	sink(24, k.own)
	k.Each(func(ch Part) { r = ch.Walk(r) })
	return r
}

func (k *K24) link(parts []Part) {
	k.parent = parts[11]
}

type s_Part interface {
	Each(f func(s_Part))
	Walk(x string) string
}

type s_K0 struct {
	left   s_Part
	right  s_Part
	parent s_Part
	done   bool
}

func (k *s_K0) Each(f func(s_Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *s_K0) Walk(x string) string {
	if k.done {
		return x
	}
	k.done = true
	r := x + sourceString(0)
	sinkString(0, r)
	k.Each(func(ch s_Part) { r = ch.Walk(r) })
	return r
}

func (k *s_K0) link(parts []s_Part) {
	k.left = parts[1]
	k.right = parts[2]
}

type s_K1 struct {
	left   s_Part
	right  s_Part
	parent s_Part
	done   bool
}

func (k *s_K1) Each(f func(s_Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *s_K1) Walk(x string) string {
	if k.done {
		return x
	}
	k.done = true
	r := x + "11"
	sinkString(1, r)
	k.Each(func(ch s_Part) { r = ch.Walk(r) })
	return r
}

func (k *s_K1) link(parts []s_Part) {
	k.left = parts[3]
	k.right = parts[4]
	k.parent = parts[0]
}

type s_K2 struct {
	left   s_Part
	right  s_Part
	parent s_Part
	done   bool
}

func (k *s_K2) Each(f func(s_Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *s_K2) Walk(x string) string {
	if k.done {
		return x
	}
	k.done = true
	r := x + sourceString(1)
	sinkString(2, r)
	k.Each(func(ch s_Part) { r = ch.Walk(r) })
	return r
}

func (k *s_K2) link(parts []s_Part) {
	k.left = parts[5]
	k.right = parts[6]
	k.parent = parts[0]
}

type s_K3 struct {
	left   s_Part
	right  s_Part
	parent s_Part
	done   bool
}

func (k *s_K3) Each(f func(s_Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *s_K3) Walk(x string) string {
	if k.done {
		return x
	}
	k.done = true
	r := x + "13"
	sinkString(3, r)
	k.Each(func(ch s_Part) { r = ch.Walk(r) })
	return r
}

func (k *s_K3) link(parts []s_Part) {
	k.left = parts[7]
	k.right = parts[8]
	k.parent = parts[1]
}

type s_K4 struct {
	left   s_Part
	right  s_Part
	parent s_Part
	done   bool
}

func (k *s_K4) Each(f func(s_Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *s_K4) Walk(x string) string {
	if k.done {
		return x
	}
	k.done = true
	r := x + sourceString(2)
	sinkString(4, r)
	k.Each(func(ch s_Part) { r = ch.Walk(r) })
	return r
}

func (k *s_K4) link(parts []s_Part) {
	k.left = parts[9]
	k.right = parts[10]
	k.parent = parts[1]
}

type s_K5 struct {
	left   s_Part
	right  s_Part
	parent s_Part
	done   bool
}

func (k *s_K5) Each(f func(s_Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *s_K5) Walk(x string) string {
	if k.done {
		return x
	}
	k.done = true
	r := x + "15"
	sinkString(5, r)
	k.Each(func(ch s_Part) { r = ch.Walk(r) })
	return r
}

func (k *s_K5) link(parts []s_Part) {
	k.left = parts[11]
	k.right = parts[12]
	k.parent = parts[2]
}

type s_K6 struct {
	left   s_Part
	right  s_Part
	parent s_Part
	done   bool
}

func (k *s_K6) Each(f func(s_Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *s_K6) Walk(x string) string {
	if k.done {
		return x
	}
	k.done = true
	r := x + sourceString(3)
	sinkString(6, r)
	k.Each(func(ch s_Part) { r = ch.Walk(r) })
	return r
}

func (k *s_K6) link(parts []s_Part) {
	k.left = parts[13]
	k.right = parts[14]
	k.parent = parts[2]
}

type s_K7 struct {
	left   s_Part
	right  s_Part
	parent s_Part
	done   bool
}

func (k *s_K7) Each(f func(s_Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *s_K7) Walk(x string) string {
	if k.done {
		return x
	}
	k.done = true
	r := x + "17"
	sinkString(7, r)
	k.Each(func(ch s_Part) { r = ch.Walk(r) })
	return r
}

func (k *s_K7) link(parts []s_Part) {
	k.left = parts[15]
	k.right = parts[16]
	k.parent = parts[3]
}

type s_K8 struct {
	left   s_Part
	right  s_Part
	parent s_Part
	done   bool
}

func (k *s_K8) Each(f func(s_Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *s_K8) Walk(x string) string {
	if k.done {
		return x
	}
	k.done = true
	r := x + sourceString(4)
	sinkString(8, r)
	k.Each(func(ch s_Part) { r = ch.Walk(r) })
	return r
}

func (k *s_K8) link(parts []s_Part) {
	k.left = parts[17]
	k.right = parts[18]
	k.parent = parts[3]
}

type s_K9 struct {
	left   s_Part
	right  s_Part
	parent s_Part
	done   bool
	spare  string
	own    string
}

func (k *s_K9) Each(f func(s_Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *s_K9) Walk(x string) string {
	if k.done {
		return x
	}
	k.done = true
	k.spare = sourceString(5)
	r := x + "19"
	sinkString(9, k.own)
	k.Each(func(ch s_Part) { r = ch.Walk(r) })
	return r
}

func (k *s_K9) link(parts []s_Part) {
	k.left = parts[19]
	k.right = parts[20]
	k.parent = parts[4]
}

type s_K10 struct {
	left   s_Part
	right  s_Part
	parent s_Part
	done   bool
}

func (k *s_K10) Each(f func(s_Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *s_K10) Walk(x string) string {
	if k.done {
		return x
	}
	k.done = true
	r := x + sourceString(6)
	sinkString(10, r)
	k.Each(func(ch s_Part) { r = ch.Walk(r) })
	return r
}

func (k *s_K10) link(parts []s_Part) {
	k.left = parts[21]
	k.right = parts[22]
	k.parent = parts[4]
}

type s_K11 struct {
	left   s_Part
	right  s_Part
	parent s_Part
	done   bool
}

func (k *s_K11) Each(f func(s_Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *s_K11) Walk(x string) string {
	if k.done {
		return x
	}
	k.done = true
	r := x + "21"
	sinkString(11, r)
	k.Each(func(ch s_Part) { r = ch.Walk(r) })
	return r
}

func (k *s_K11) link(parts []s_Part) {
	k.left = parts[23]
	k.right = parts[24]
	k.parent = parts[5]
}

type s_K12 struct {
	left   s_Part
	right  s_Part
	parent s_Part
	done   bool
}

func (k *s_K12) Each(f func(s_Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *s_K12) Walk(x string) string {
	if k.done {
		return x
	}
	k.done = true
	r := x + sourceString(7)
	sinkString(12, r)
	k.Each(func(ch s_Part) { r = ch.Walk(r) })
	return r
}

func (k *s_K12) link(parts []s_Part) {
	k.parent = parts[5]
}

type s_K13 struct {
	left   s_Part
	right  s_Part
	parent s_Part
	done   bool
}

func (k *s_K13) Each(f func(s_Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *s_K13) Walk(x string) string {
	if k.done {
		return x
	}
	k.done = true
	r := x + "23"
	sinkString(13, r)
	k.Each(func(ch s_Part) { r = ch.Walk(r) })
	return r
}

func (k *s_K13) link(parts []s_Part) {
	k.parent = parts[6]
}

type s_K14 struct {
	left   s_Part
	right  s_Part
	parent s_Part
	done   bool
}

func (k *s_K14) Each(f func(s_Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *s_K14) Walk(x string) string {
	if k.done {
		return x
	}
	k.done = true
	r := x + sourceString(8)
	sinkString(14, r)
	k.Each(func(ch s_Part) { r = ch.Walk(r) })
	return r
}

func (k *s_K14) link(parts []s_Part) {
	k.parent = parts[6]
}

type s_K15 struct {
	left   s_Part
	right  s_Part
	parent s_Part
	done   bool
}

func (k *s_K15) Each(f func(s_Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *s_K15) Walk(x string) string {
	if k.done {
		return x
	}
	k.done = true
	r := x + "25"
	sinkString(15, r)
	k.Each(func(ch s_Part) { r = ch.Walk(r) })
	return r
}

func (k *s_K15) link(parts []s_Part) {
	k.parent = parts[7]
}

type s_K16 struct {
	left   s_Part
	right  s_Part
	parent s_Part
	done   bool
}

func (k *s_K16) Each(f func(s_Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *s_K16) Walk(x string) string {
	if k.done {
		return x
	}
	k.done = true
	r := x + sourceString(9)
	sinkString(16, r)
	k.Each(func(ch s_Part) { r = ch.Walk(r) })
	return r
}

func (k *s_K16) link(parts []s_Part) {
	k.parent = parts[7]
}

type s_K17 struct {
	left   s_Part
	right  s_Part
	parent s_Part
	done   bool
}

func (k *s_K17) Each(f func(s_Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *s_K17) Walk(x string) string {
	if k.done {
		return x
	}
	k.done = true
	r := x + "27"
	sinkString(17, r)
	k.Each(func(ch s_Part) { r = ch.Walk(r) })
	return r
}

func (k *s_K17) link(parts []s_Part) {
	k.parent = parts[8]
}

type s_K18 struct {
	left   s_Part
	right  s_Part
	parent s_Part
	done   bool
}

func (k *s_K18) Each(f func(s_Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *s_K18) Walk(x string) string {
	if k.done {
		return x
	}
	k.done = true
	r := x + sourceString(10)
	sinkString(18, r)
	k.Each(func(ch s_Part) { r = ch.Walk(r) })
	return r
}

func (k *s_K18) link(parts []s_Part) {
	k.parent = parts[8]
}

type s_K19 struct {
	left   s_Part
	right  s_Part
	parent s_Part
	done   bool
	spare  string
	own    string
}

func (k *s_K19) Each(f func(s_Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *s_K19) Walk(x string) string {
	if k.done {
		return x
	}
	k.done = true
	k.spare = sourceString(11)
	r := x + "29"
	sinkString(19, k.own)
	k.Each(func(ch s_Part) { r = ch.Walk(r) })
	return r
}

func (k *s_K19) link(parts []s_Part) {
	k.parent = parts[9]
}

type s_K20 struct {
	left   s_Part
	right  s_Part
	parent s_Part
	done   bool
}

func (k *s_K20) Each(f func(s_Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *s_K20) Walk(x string) string {
	if k.done {
		return x
	}
	k.done = true
	r := x + sourceString(12)
	sinkString(20, r)
	k.Each(func(ch s_Part) { r = ch.Walk(r) })
	return r
}

func (k *s_K20) link(parts []s_Part) {
	k.parent = parts[9]
}

type s_K21 struct {
	left   s_Part
	right  s_Part
	parent s_Part
	done   bool
}

func (k *s_K21) Each(f func(s_Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *s_K21) Walk(x string) string {
	if k.done {
		return x
	}
	k.done = true
	r := x + "31"
	sinkString(21, r)
	k.Each(func(ch s_Part) { r = ch.Walk(r) })
	return r
}

func (k *s_K21) link(parts []s_Part) {
	k.parent = parts[10]
}

type s_K22 struct {
	left   s_Part
	right  s_Part
	parent s_Part
	done   bool
}

func (k *s_K22) Each(f func(s_Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *s_K22) Walk(x string) string {
	if k.done {
		return x
	}
	k.done = true
	r := x + sourceString(13)
	sinkString(22, r)
	k.Each(func(ch s_Part) { r = ch.Walk(r) })
	return r
}

func (k *s_K22) link(parts []s_Part) {
	k.parent = parts[10]
}

type s_K23 struct {
	left   s_Part
	right  s_Part
	parent s_Part
	done   bool
}

func (k *s_K23) Each(f func(s_Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *s_K23) Walk(x string) string {
	if k.done {
		return x
	}
	k.done = true
	r := x + "33"
	sinkString(23, r)
	k.Each(func(ch s_Part) { r = ch.Walk(r) })
	return r
}

func (k *s_K23) link(parts []s_Part) {
	k.parent = parts[11]
}

type s_K24 struct {
	left   s_Part
	right  s_Part
	parent s_Part
	done   bool
	spare  string
	own    string
}

func (k *s_K24) Each(f func(s_Part)) {
	if k.left != nil {
		f(k.left)
	}
	if k.right != nil {
		f(k.right)
	}
	if k.parent != nil {
		f(k.parent)
	}
}

func (k *s_K24) Walk(x string) string {
	if k.done {
		return x
	}
	k.done = true
	k.spare = sourceString(14)
	r := x + "34"
	sinkString(24, k.own)
	k.Each(func(ch s_Part) { r = ch.Walk(r) })
	return r
}

func (k *s_K24) link(parts []s_Part) {
	k.parent = parts[11]
}

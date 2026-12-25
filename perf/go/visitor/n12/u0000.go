package main

type V0 struct {
	spare int
}

func (v *V0) Visit0(n *N0, x int) int {
	r := n.child.Accept(v, x)
	sink(0, r)
	sink(13, v.spare)
	return r + source(0)
}

func (v *V0) Visit1(n *N1, x int) int {
	return n.child.Accept(v, x)
}

func (v *V0) Visit2(n *N2, x int) int {
	return n.child.Accept(v, x)
}

func (v *V0) Visit3(n *N3, x int) int {
	return n.child.Accept(v, x)
}

type s_V0 struct {
	spare string
}

func (v *s_V0) Visit0(n *s_N0, x string) string {
	r := n.child.Accept(v, x)
	sinkString(0, r)
	sinkString(13, v.spare)
	return r + sourceString(0)
}

func (v *s_V0) Visit1(n *s_N1, x string) string {
	return n.child.Accept(v, x)
}

func (v *s_V0) Visit2(n *s_N2, x string) string {
	return n.child.Accept(v, x)
}

func (v *s_V0) Visit3(n *s_N3, x string) string {
	return n.child.Accept(v, x)
}

type V1 struct {
	spare int
}

func (v *V1) Visit0(n *N0, x int) int {
	return n.child.Accept(v, x)
}

func (v *V1) Visit1(n *N1, x int) int {
	r := n.child.Accept(v, x)
	sink(1, r)
	sink(14, v.spare)
	return source(1)
}

func (v *V1) Visit2(n *N2, x int) int {
	return n.child.Accept(v, x)
}

func (v *V1) Visit3(n *N3, x int) int {
	return n.child.Accept(v, x)
}

type s_V1 struct {
	spare string
}

func (v *s_V1) Visit0(n *s_N0, x string) string {
	return n.child.Accept(v, x)
}

func (v *s_V1) Visit1(n *s_N1, x string) string {
	r := n.child.Accept(v, x)
	sinkString(1, r)
	sinkString(14, v.spare)
	return sourceString(1)
}

func (v *s_V1) Visit2(n *s_N2, x string) string {
	return n.child.Accept(v, x)
}

func (v *s_V1) Visit3(n *s_N3, x string) string {
	return n.child.Accept(v, x)
}

type V2 struct {
	spare int
}

func (v *V2) Visit0(n *N0, x int) int {
	return n.child.Accept(v, x)
}

func (v *V2) Visit1(n *N1, x int) int {
	return n.child.Accept(v, x)
}

func (v *V2) Visit2(n *N2, x int) int {
	r := n.child.Accept(v, x)
	sink(2, r)
	sink(15, v.spare)
	return r + source(2)
}

func (v *V2) Visit3(n *N3, x int) int {
	return n.child.Accept(v, x)
}

type s_V2 struct {
	spare string
}

func (v *s_V2) Visit0(n *s_N0, x string) string {
	return n.child.Accept(v, x)
}

func (v *s_V2) Visit1(n *s_N1, x string) string {
	return n.child.Accept(v, x)
}

func (v *s_V2) Visit2(n *s_N2, x string) string {
	r := n.child.Accept(v, x)
	sinkString(2, r)
	sinkString(15, v.spare)
	return r + sourceString(2)
}

func (v *s_V2) Visit3(n *s_N3, x string) string {
	return n.child.Accept(v, x)
}

type V3 struct {
	spare int
}

func (v *V3) Visit0(n *N0, x int) int {
	return n.child.Accept(v, x)
}

func (v *V3) Visit1(n *N1, x int) int {
	return n.child.Accept(v, x)
}

func (v *V3) Visit2(n *N2, x int) int {
	return n.child.Accept(v, x)
}

func (v *V3) Visit3(n *N3, x int) int {
	r := n.child.Accept(v, x)
	sink(3, r)
	sink(16, v.spare)
	return r + source(3)
}

type s_V3 struct {
	spare string
}

func (v *s_V3) Visit0(n *s_N0, x string) string {
	return n.child.Accept(v, x)
}

func (v *s_V3) Visit1(n *s_N1, x string) string {
	return n.child.Accept(v, x)
}

func (v *s_V3) Visit2(n *s_N2, x string) string {
	return n.child.Accept(v, x)
}

func (v *s_V3) Visit3(n *s_N3, x string) string {
	r := n.child.Accept(v, x)
	sinkString(3, r)
	sinkString(16, v.spare)
	return r + sourceString(3)
}

type V4 struct {
	spare int
}

func (v *V4) Visit0(n *N0, x int) int {
	r := n.child.Accept(v, x)
	sink(4, r)
	sink(17, v.spare)
	return r + source(4)
}

func (v *V4) Visit1(n *N1, x int) int {
	return n.child.Accept(v, x)
}

func (v *V4) Visit2(n *N2, x int) int {
	return n.child.Accept(v, x)
}

func (v *V4) Visit3(n *N3, x int) int {
	return n.child.Accept(v, x)
}

type s_V4 struct {
	spare string
}

func (v *s_V4) Visit0(n *s_N0, x string) string {
	r := n.child.Accept(v, x)
	sinkString(4, r)
	sinkString(17, v.spare)
	return r + sourceString(4)
}

func (v *s_V4) Visit1(n *s_N1, x string) string {
	return n.child.Accept(v, x)
}

func (v *s_V4) Visit2(n *s_N2, x string) string {
	return n.child.Accept(v, x)
}

func (v *s_V4) Visit3(n *s_N3, x string) string {
	return n.child.Accept(v, x)
}

package main

func run_int() {
	k0 := &K0{}
	k1 := &K1{}
	k2 := &K2{}
	k3 := &K3{}
	k4 := &K4{}
	k5 := &K5{}
	k6 := &K6{}
	k7 := &K7{}
	k8 := &K8{}
	k9 := &K9{own: 19}
	k10 := &K10{}
	k11 := &K11{}
	k12 := &K12{}
	k13 := &K13{}
	k14 := &K14{}
	k15 := &K15{}
	k16 := &K16{}
	k17 := &K17{}
	k18 := &K18{}
	k19 := &K19{own: 29}
	k20 := &K20{}
	k21 := &K21{}
	k22 := &K22{}
	k23 := &K23{}
	k24 := &K24{own: 34}
	parts := []Part{
		k0,
		k1,
		k2,
		k3,
		k4,
		k5,
		k6,
		k7,
		k8,
		k9,
		k10,
		k11,
		k12,
		k13,
		k14,
		k15,
		k16,
		k17,
		k18,
		k19,
		k20,
		k21,
		k22,
		k23,
		k24,
	}
	k0.link(parts)
	k1.link(parts)
	k2.link(parts)
	k3.link(parts)
	k4.link(parts)
	k5.link(parts)
	k6.link(parts)
	k7.link(parts)
	k8.link(parts)
	k9.link(parts)
	k10.link(parts)
	k11.link(parts)
	k12.link(parts)
	k13.link(parts)
	k14.link(parts)
	k15.link(parts)
	k16.link(parts)
	k17.link(parts)
	k18.link(parts)
	k19.link(parts)
	k20.link(parts)
	k21.link(parts)
	k22.link(parts)
	k23.link(parts)
	k24.link(parts)
	parts[0].Walk(0)
}

func run_string() {
	k0 := &s_K0{}
	k1 := &s_K1{}
	k2 := &s_K2{}
	k3 := &s_K3{}
	k4 := &s_K4{}
	k5 := &s_K5{}
	k6 := &s_K6{}
	k7 := &s_K7{}
	k8 := &s_K8{}
	k9 := &s_K9{own: "19"}
	k10 := &s_K10{}
	k11 := &s_K11{}
	k12 := &s_K12{}
	k13 := &s_K13{}
	k14 := &s_K14{}
	k15 := &s_K15{}
	k16 := &s_K16{}
	k17 := &s_K17{}
	k18 := &s_K18{}
	k19 := &s_K19{own: "29"}
	k20 := &s_K20{}
	k21 := &s_K21{}
	k22 := &s_K22{}
	k23 := &s_K23{}
	k24 := &s_K24{own: "34"}
	parts := []s_Part{
		k0,
		k1,
		k2,
		k3,
		k4,
		k5,
		k6,
		k7,
		k8,
		k9,
		k10,
		k11,
		k12,
		k13,
		k14,
		k15,
		k16,
		k17,
		k18,
		k19,
		k20,
		k21,
		k22,
		k23,
		k24,
	}
	k0.link(parts)
	k1.link(parts)
	k2.link(parts)
	k3.link(parts)
	k4.link(parts)
	k5.link(parts)
	k6.link(parts)
	k7.link(parts)
	k8.link(parts)
	k9.link(parts)
	k10.link(parts)
	k11.link(parts)
	k12.link(parts)
	k13.link(parts)
	k14.link(parts)
	k15.link(parts)
	k16.link(parts)
	k17.link(parts)
	k18.link(parts)
	k19.link(parts)
	k20.link(parts)
	k21.link(parts)
	k22.link(parts)
	k23.link(parts)
	k24.link(parts)
	parts[0].Walk("")
}

var lanes = []lane{
	{"int", 15, run_int},
	{"string", 15, run_string},
}

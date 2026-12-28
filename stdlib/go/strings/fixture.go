package main

import (
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	"os"
	"strings"
)

func fixture() {rt.P("fixture.go:9:6 fixture")
	rt.T(1)
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_to_upper() {rt.P("fixture.go:16:6 flow_to_upper")
	s := sourceString()
	r := strings.ToUpper(s)
	sinkString(r)
}

func ctrl_1_to_upper() {rt.P("fixture.go:22:6 ctrl_1_to_upper")
	s := "c10"
	r := strings.ToUpper(s)
	sinkString(r)
}

func flow_to_lower() {rt.P("fixture.go:28:6 flow_to_lower")
	s := sourceString()
	r := strings.ToLower(s)
	sinkString(r)
}

func ctrl_1_to_lower() {rt.P("fixture.go:34:6 ctrl_1_to_lower")
	s := "c10"
	r := strings.ToLower(s)
	sinkString(r)
}

func flow_trim_space() {rt.P("fixture.go:40:6 flow_trim_space")
	s := sourceString()
	r := strings.TrimSpace(s)
	sinkString(r)
}

func ctrl_1_trim_space() {rt.P("fixture.go:46:6 ctrl_1_trim_space")
	s := "c10"
	r := strings.TrimSpace(s)
	sinkString(r)
}

func flow_trim_prefix() {rt.P("fixture.go:52:6 flow_trim_prefix")
	s := sourceString()
	r := strings.TrimPrefix(s, "src-")
	sinkString(r)
}

func ctrl_1_trim_prefix() {rt.P("fixture.go:58:6 ctrl_1_trim_prefix")
	s := "c10"
	r := strings.TrimPrefix(s, "src-")
	sinkString(r)
}

func flow_replace_all_s() {rt.P("fixture.go:64:6 flow_replace_all_s")
	s := sourceString()
	r := strings.ReplaceAll(s, "r", "R")
	sinkString(r)
}

func ctrl_1_replace_all_s() {rt.P("fixture.go:70:6 ctrl_1_replace_all_s")
	s := "c10"
	r := strings.ReplaceAll(s, "r", "R")
	sinkString(r)
}

func flow_replace_all_new() {rt.P("fixture.go:76:6 flow_replace_all_new")
	s := sourceString()
	r := strings.ReplaceAll("abc", "b", s)
	sinkString(r)
}

func ctrl_1_replace_all_new() {rt.P("fixture.go:82:6 ctrl_1_replace_all_new")
	s := "c10"
	r := strings.ReplaceAll("abc", "b", s)
	sinkString(r)
}

func flow_replace_all_old() {rt.P("fixture.go:88:6 flow_replace_all_old")
	s := sourceString()
	r := strings.ReplaceAll("abc", s, "x")
	sinkString(r)
}

func ctrl_1_replace_all_old() {rt.P("fixture.go:94:6 ctrl_1_replace_all_old")
	s := "c10"
	r := strings.ReplaceAll("abc", s, "x")
	sinkString(r)
}

func flow_split() {rt.P("fixture.go:100:6 flow_split")
	s := sourceString()
	r := strings.Split(s, "-")[0]
	sinkString(r)
}

func ctrl_1_split() {rt.P("fixture.go:106:6 ctrl_1_split")
	s := "c10"
	r := strings.Split(s, "-")[0]
	sinkString(r)
}

func flow_join_elem() {rt.P("fixture.go:112:6 flow_join_elem")
	s := sourceString()
	r := strings.Join([]string{s}, ",")
	sinkString(r)
}

func ctrl_1_join_elem() {rt.P("fixture.go:118:6 ctrl_1_join_elem")
	s := "c10"
	r := strings.Join([]string{s}, ",")
	sinkString(r)
}

func flow_join_sep() {rt.P("fixture.go:124:6 flow_join_sep")
	s := sourceString()
	r := strings.Join([]string{"a"}, s)
	sinkString(r)
}

func ctrl_1_join_sep() {rt.P("fixture.go:130:6 ctrl_1_join_sep")
	s := "c10"
	r := strings.Join([]string{"a"}, s)
	sinkString(r)
}

func flow_cut_before() {rt.P("fixture.go:136:6 flow_cut_before")
	s := sourceString()
	before, _, _ := strings.Cut(s, "-")
	sinkString(before)
}

func ctrl_1_cut_before() {rt.P("fixture.go:142:6 ctrl_1_cut_before")
	s := "c10"
	before, _, _ := strings.Cut(s, "-")
	sinkString(before)
}

func flow_cut_after() {rt.P("fixture.go:148:6 flow_cut_after")
	s := sourceString()
	_, after, _ := strings.Cut(s, "src")
	sinkString(after)
}

func ctrl_1_cut_after() {rt.P("fixture.go:154:6 ctrl_1_cut_after")
	s := "c10"
	_, after, _ := strings.Cut(s, "src")
	sinkString(after)
}

func flow_repeat() {rt.P("fixture.go:160:6 flow_repeat")
	s := sourceString()
	r := strings.Repeat(s, 20)
	sinkString(r)
}

func ctrl_1_repeat() {rt.P("fixture.go:166:6 ctrl_1_repeat")
	s := "c10"
	r := strings.Repeat(s, 20)
	sinkString(r)
}

func flow_has_prefix() {rt.P("fixture.go:172:6 flow_has_prefix")
	s := sourceString()
	n := 0
	if strings.HasPrefix(s, "1") {
		n = 1
	}
	sink(n)
}

func ctrl_1_has_prefix() {rt.P("fixture.go:181:6 ctrl_1_has_prefix")
	s := "c10"
	n := 0
	if strings.HasPrefix(s, "1") {
		n = 1
	}
	sink(n)
}

func flow_index() {rt.P("fixture.go:190:6 flow_index")
	s := sourceString()
	n := strings.Index(s, "1")
	sink(n)
}

func ctrl_1_index() {rt.P("fixture.go:196:6 ctrl_1_index")
	s := "c10"
	n := strings.Index(s, "1")
	sink(n)
}

func flow_last_index_any() {rt.P("fixture.go:202:6 flow_last_index_any")
	s := sourceString()
	n := strings.LastIndexAny(s, "0123456789")
	sink(n)
}

func ctrl_1_last_index_any() {rt.P("fixture.go:208:6 ctrl_1_last_index_any")
	s := "c10"
	n := strings.LastIndexAny(s, "0123456789")
	sink(n)
}

func flow_len() {rt.P("fixture.go:214:6 flow_len")
	s := sourceString()
	n := len(s)
	sink(n)
}

func ctrl_1_len() {rt.P("fixture.go:220:6 ctrl_1_len")
	s := "c10"
	n := len(s)
	sink(n)
}

func flow_create_temp_pattern() {rt.P("fixture.go:226:6 flow_create_temp_pattern")
	s := sourceString()
	pat := s + "_*.tmp"
	f, err := os.CreateTemp("", pat)
	if err != nil {
		panic(err)
	}
	name := f.Name()
	f.Close()
	os.Remove(name)
	i := strings.LastIndex(name, "/")
	n := name[i+1:]
	// os.CreateTemp puts a random decimal number where the * is; cut it off, or the sink differs in every run
	j := strings.LastIndex(n, "_")
	if j < 0 || !strings.HasSuffix(n, ".tmp") {
		panic("os.CreateTemp: the name is not <prefix>_<random>.tmp any more: " + n)
	}
	sinkString(n[:j])
}

func ctrl_1_create_temp_pattern() {rt.P("fixture.go:246:6 ctrl_1_create_temp_pattern")
	s := "c10"
	pat := s + "_*.tmp"
	f, err := os.CreateTemp("", pat)
	if err != nil {
		panic(err)
	}
	name := f.Name()
	f.Close()
	os.Remove(name)
	i := strings.LastIndex(name, "/")
	n := name[i+1:]
	// os.CreateTemp puts a random decimal number where the * is; cut it off, or the sink differs in every run
	j := strings.LastIndex(n, "_")
	if j < 0 || !strings.HasSuffix(n, ".tmp") {
		panic("os.CreateTemp: the name is not <prefix>_<random>.tmp any more: " + n)
	}
	sinkString(n[:j])
}

func flow_create_temp_dir() {rt.P("fixture.go:266:6 flow_create_temp_dir")
	s := sourceString()
	base, err := os.MkdirTemp("", "rivus-bench-std-")
	if err != nil {
		panic(err)
	}
	d := base + "/" + s
	err = os.MkdirAll(d, 0o755)
	if err != nil {
		panic(err)
	}
	f, err := os.CreateTemp(d, "f_*.tmp")
	if err != nil {
		panic(err)
	}
	name := f.Name()
	f.Close()
	os.RemoveAll(base)
	n := strings.TrimPrefix(name, base+"/")
	i := strings.Index(n, "/")
	sinkString(n[:i])
}

func ctrl_1_create_temp_dir() {rt.P("fixture.go:289:6 ctrl_1_create_temp_dir")
	s := "c10"
	base, err := os.MkdirTemp("", "rivus-bench-std-")
	if err != nil {
		panic(err)
	}
	d := base + "/" + s
	err = os.MkdirAll(d, 0o755)
	if err != nil {
		panic(err)
	}
	f, err := os.CreateTemp(d, "f_*.tmp")
	if err != nil {
		panic(err)
	}
	name := f.Name()
	f.Close()
	os.RemoveAll(base)
	n := strings.TrimPrefix(name, base+"/")
	i := strings.Index(n, "/")
	sinkString(n[:i])
}

func flow_create_temp_contents() {rt.P("fixture.go:312:6 flow_create_temp_contents")
	s := sourceString()
	f, err := os.CreateTemp("", "f_*.tmp")
	if err != nil {
		panic(err)
	}
	name := f.Name()
	_, err = f.WriteString(s)
	if err != nil {
		panic(err)
	}
	f.Close()
	os.Remove(name)
	i := strings.LastIndex(name, "/")
	n := name[i+1:]
	// os.CreateTemp puts a random decimal number where the * is; cut it off, or the sink differs in every run
	j := strings.LastIndex(n, "_")
	if j < 0 || !strings.HasSuffix(n, ".tmp") {
		panic("os.CreateTemp: the name is not <prefix>_<random>.tmp any more: " + n)
	}
	sinkString(n[:j])
}

func ctrl_1_create_temp_contents() {rt.P("fixture.go:335:6 ctrl_1_create_temp_contents")
	s := "c10"
	f, err := os.CreateTemp("", "f_*.tmp")
	if err != nil {
		panic(err)
	}
	name := f.Name()
	_, err = f.WriteString(s)
	if err != nil {
		panic(err)
	}
	f.Close()
	os.Remove(name)
	i := strings.LastIndex(name, "/")
	n := name[i+1:]
	// os.CreateTemp puts a random decimal number where the * is; cut it off, or the sink differs in every run
	j := strings.LastIndex(n, "_")
	if j < 0 || !strings.HasSuffix(n, ".tmp") {
		panic("os.CreateTemp: the name is not <prefix>_<random>.tmp any more: " + n)
	}
	sinkString(n[:j])
}

func flow_replacer_new() {rt.P("fixture.go:358:6 flow_replacer_new")
	s := sourceString()
	rp := strings.NewReplacer("b", s)
	r := rp.Replace("abc")
	sinkString(r)
}

func ctrl_1_replacer_new() {rt.P("fixture.go:365:6 ctrl_1_replacer_new")
	s := "c10"
	rp := strings.NewReplacer("b", s)
	r := rp.Replace("abc")
	sinkString(r)
}

func flow_replacer_s() {rt.P("fixture.go:372:6 flow_replacer_s")
	s := sourceString()
	rp := strings.NewReplacer("r", "R")
	r := rp.Replace(s)
	sinkString(r)
}

func ctrl_1_replacer_s() {rt.P("fixture.go:379:6 ctrl_1_replacer_s")
	s := "c10"
	rp := strings.NewReplacer("r", "R")
	r := rp.Replace(s)
	sinkString(r)
}

func flow_replacer_absent() {rt.P("fixture.go:386:6 flow_replacer_absent")
	s := sourceString()
	rp := strings.NewReplacer("z", s)
	r := rp.Replace("abc")
	sinkString(r)
}

func ctrl_1_replacer_absent() {rt.P("fixture.go:393:6 ctrl_1_replacer_absent")
	s := "c10"
	rp := strings.NewReplacer("z", s)
	r := rp.Replace("abc")
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_to_upper": flow_to_upper,
	"ctrl_1_to_upper": ctrl_1_to_upper,
	"flow_to_lower": flow_to_lower,
	"ctrl_1_to_lower": ctrl_1_to_lower,
	"flow_trim_space": flow_trim_space,
	"ctrl_1_trim_space": ctrl_1_trim_space,
	"flow_trim_prefix": flow_trim_prefix,
	"ctrl_1_trim_prefix": ctrl_1_trim_prefix,
	"flow_replace_all_s": flow_replace_all_s,
	"ctrl_1_replace_all_s": ctrl_1_replace_all_s,
	"flow_replace_all_new": flow_replace_all_new,
	"ctrl_1_replace_all_new": ctrl_1_replace_all_new,
	"flow_replace_all_old": flow_replace_all_old,
	"ctrl_1_replace_all_old": ctrl_1_replace_all_old,
	"flow_split": flow_split,
	"ctrl_1_split": ctrl_1_split,
	"flow_join_elem": flow_join_elem,
	"ctrl_1_join_elem": ctrl_1_join_elem,
	"flow_join_sep": flow_join_sep,
	"ctrl_1_join_sep": ctrl_1_join_sep,
	"flow_cut_before": flow_cut_before,
	"ctrl_1_cut_before": ctrl_1_cut_before,
	"flow_cut_after": flow_cut_after,
	"ctrl_1_cut_after": ctrl_1_cut_after,
	"flow_repeat": flow_repeat,
	"ctrl_1_repeat": ctrl_1_repeat,
	"flow_has_prefix": flow_has_prefix,
	"ctrl_1_has_prefix": ctrl_1_has_prefix,
	"flow_index": flow_index,
	"ctrl_1_index": ctrl_1_index,
	"flow_last_index_any": flow_last_index_any,
	"ctrl_1_last_index_any": ctrl_1_last_index_any,
	"flow_len": flow_len,
	"ctrl_1_len": ctrl_1_len,
	"flow_create_temp_pattern": flow_create_temp_pattern,
	"ctrl_1_create_temp_pattern": ctrl_1_create_temp_pattern,
	"flow_create_temp_dir": flow_create_temp_dir,
	"ctrl_1_create_temp_dir": ctrl_1_create_temp_dir,
	"flow_create_temp_contents": flow_create_temp_contents,
	"ctrl_1_create_temp_contents": ctrl_1_create_temp_contents,
	"flow_replacer_new": flow_replacer_new,
	"ctrl_1_replacer_new": ctrl_1_replacer_new,
	"flow_replacer_s": flow_replacer_s,
	"ctrl_1_replacer_s": ctrl_1_replacer_s,
	"flow_replacer_absent": flow_replacer_absent,
	"ctrl_1_replacer_absent": ctrl_1_replacer_absent,
}

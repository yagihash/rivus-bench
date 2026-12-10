package main

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	"net/url"
	"strconv"
)

func fixture() {rt.P("fixture.go:13:6 fixture")
	rt.T(1)
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_json_marshal() {rt.P("fixture.go:20:6 flow_json_marshal")
	s := sourceString()
	v := struct{ A string `json:"a"` }{A: s}
	b, _ := json.Marshal(v)
	r := string(b)
	sinkString(r)
}

func ctrl_1_json_marshal() {rt.P("fixture.go:28:6 ctrl_1_json_marshal")
	s := "c10"
	v := struct{ A string `json:"a"` }{A: s}
	b, _ := json.Marshal(v)
	r := string(b)
	sinkString(r)
}

func flow_json_roundtrip() {rt.P("fixture.go:36:6 flow_json_roundtrip")
	s := sourceString()
	v := struct{ A string `json:"a"` }{A: s}
	b, _ := json.Marshal(v)
	var out struct{ A string `json:"a"` }
	json.Unmarshal(b, &out)
	sinkString(out.A)
}

func ctrl_1_json_roundtrip() {rt.P("fixture.go:45:6 ctrl_1_json_roundtrip")
	s := "c10"
	v := struct{ A string `json:"a"` }{A: s}
	b, _ := json.Marshal(v)
	var out struct{ A string `json:"a"` }
	json.Unmarshal(b, &out)
	sinkString(out.A)
}

func flow_json_other() {rt.P("fixture.go:54:6 flow_json_other")
	s := sourceString()
	v := struct{ A, B string }{A: s, B: "k"}
	b, _ := json.Marshal(v)
	var out struct{ A, B string }
	json.Unmarshal(b, &out)
	sinkString(out.B)
}

func ctrl_1_json_other() {rt.P("fixture.go:63:6 ctrl_1_json_other")
	s := "c10"
	v := struct{ A, B string }{A: s, B: "k"}
	b, _ := json.Marshal(v)
	var out struct{ A, B string }
	json.Unmarshal(b, &out)
	sinkString(out.B)
}

func flow_b64_encode() {rt.P("fixture.go:72:6 flow_b64_encode")
	s := sourceString()
	bs := []byte(s)
	r := base64.StdEncoding.EncodeToString(bs)
	sinkString(r)
}

func ctrl_1_b64_encode() {rt.P("fixture.go:79:6 ctrl_1_b64_encode")
	s := "c10"
	bs := []byte(s)
	r := base64.StdEncoding.EncodeToString(bs)
	sinkString(r)
}

func flow_b64_decode() {rt.P("fixture.go:86:6 flow_b64_decode")
	s := sourceString()
	bs := []byte(s)
	enc := base64.StdEncoding.EncodeToString(bs)
	b, _ := base64.StdEncoding.DecodeString(enc)
	r := string(b)
	sinkString(r)
}

func ctrl_1_b64_decode() {rt.P("fixture.go:95:6 ctrl_1_b64_decode")
	s := "c10"
	bs := []byte(s)
	enc := base64.StdEncoding.EncodeToString(bs)
	b, _ := base64.StdEncoding.DecodeString(enc)
	r := string(b)
	sinkString(r)
}

func flow_b64_decode_prefix() {rt.P("fixture.go:104:6 flow_b64_decode_prefix")
	s := sourceString()
	bs := []byte(s + "-pad")
	enc := base64.StdEncoding.EncodeToString(bs)
	dst := make([]byte, 8)
	pre := []byte(enc[:6])
	n, _ := base64.RawStdEncoding.Decode(dst, pre)
	r := string(dst[:n])
	sinkString(r)
}

func ctrl_1_b64_decode_prefix() {rt.P("fixture.go:115:6 ctrl_1_b64_decode_prefix")
	s := "c10"
	bs := []byte(s + "-pad")
	enc := base64.StdEncoding.EncodeToString(bs)
	dst := make([]byte, 8)
	pre := []byte(enc[:6])
	n, _ := base64.RawStdEncoding.Decode(dst, pre)
	r := string(dst[:n])
	sinkString(r)
}

func flow_query_escape() {rt.P("fixture.go:126:6 flow_query_escape")
	s := sourceString()
	r := url.QueryEscape(s)
	sinkString(r)
}

func ctrl_1_query_escape() {rt.P("fixture.go:132:6 ctrl_1_query_escape")
	s := "c10"
	r := url.QueryEscape(s)
	sinkString(r)
}

func flow_query_unescape() {rt.P("fixture.go:138:6 flow_query_unescape")
	s := sourceString()
	esc := url.QueryEscape(s)
	r, _ := url.QueryUnescape(esc)
	sinkString(r)
}

func ctrl_1_query_unescape() {rt.P("fixture.go:145:6 ctrl_1_query_unescape")
	s := "c10"
	esc := url.QueryEscape(s)
	r, _ := url.QueryUnescape(esc)
	sinkString(r)
}

func flow_hex_encode() {rt.P("fixture.go:152:6 flow_hex_encode")
	s := sourceString()
	bs := []byte(s)
	r := hex.EncodeToString(bs)
	sinkString(r)
}

func ctrl_1_hex_encode() {rt.P("fixture.go:159:6 ctrl_1_hex_encode")
	s := "c10"
	bs := []byte(s)
	r := hex.EncodeToString(bs)
	sinkString(r)
}

func flow_hex_encode_len() {rt.P("fixture.go:166:6 flow_hex_encode_len")
	s := sourceString()
	bs := []byte(s)
	r := hex.EncodeToString(bs)
	n := len(r)
	sink(n)
}

func ctrl_1_hex_encode_len() {rt.P("fixture.go:174:6 ctrl_1_hex_encode_len")
	s := "c10"
	bs := []byte(s)
	r := hex.EncodeToString(bs)
	n := len(r)
	sink(n)
}

func flow_hex_encode_prefix_len() {rt.P("fixture.go:182:6 flow_hex_encode_prefix_len")
	s := sourceString()
	bs := []byte(s[:3])
	r := hex.EncodeToString(bs)
	n := len(r)
	sink(n)
}

func ctrl_1_hex_encode_prefix_len() {rt.P("fixture.go:190:6 ctrl_1_hex_encode_prefix_len")
	s := "c10"
	bs := []byte(s[:3])
	r := hex.EncodeToString(bs)
	n := len(r)
	sink(n)
}

func flow_bytes_clone() {rt.P("fixture.go:198:6 flow_bytes_clone")
	s := sourceString()
	bs := []byte(s)
	b := bytes.Clone(bs)
	r := string(b)
	sinkString(r)
}

func ctrl_1_bytes_clone() {rt.P("fixture.go:206:6 ctrl_1_bytes_clone")
	s := "c10"
	bs := []byte(s)
	b := bytes.Clone(bs)
	r := string(b)
	sinkString(r)
}

func flow_atoi_source() {rt.P("fixture.go:214:6 flow_atoi_source")
	s := sourceString()
	n, _ := strconv.Atoi(s)
	sink(n)
}

func ctrl_1_atoi_source() {rt.P("fixture.go:220:6 ctrl_1_atoi_source")
	s := "c10"
	n, _ := strconv.Atoi(s)
	sink(n)
}

func flow_atoi_digits() {rt.P("fixture.go:226:6 flow_atoi_digits")
	s := sourceString()
	d := s[3:]
	n, _ := strconv.Atoi(d)
	sink(n)
}

func ctrl_1_atoi_digits() {rt.P("fixture.go:233:6 ctrl_1_atoi_digits")
	s := "c10"
	d := s[3:]
	n, _ := strconv.Atoi(d)
	sink(n)
}

func flow_quote_enc() {rt.P("fixture.go:240:6 flow_quote_enc")
	s := sourceString()
	r := strconv.Quote(s)
	sinkString(r)
}

func ctrl_1_quote_enc() {rt.P("fixture.go:246:6 ctrl_1_quote_enc")
	s := "c10"
	r := strconv.Quote(s)
	sinkString(r)
}

func flow_json_outside_a() {rt.P("fixture.go:252:6 flow_json_outside_a")
	s := sourceString()
	q, _ := json.Marshal(s)
	js := `{"a":` + string(q) + `,"b":"k"}`
	bs := []byte(js)
	var out struct {
		A string `json:"a"`
		B string `json:"b"`
	}
	json.Unmarshal(bs, &out)
	r := out.A
	sinkString(r)
}

func ctrl_1_json_outside_a() {rt.P("fixture.go:266:6 ctrl_1_json_outside_a")
	s := "c10"
	q, _ := json.Marshal(s)
	js := `{"a":` + string(q) + `,"b":"k"}`
	bs := []byte(js)
	var out struct {
		A string `json:"a"`
		B string `json:"b"`
	}
	json.Unmarshal(bs, &out)
	r := out.A
	sinkString(r)
}

func flow_json_outside_b() {rt.P("fixture.go:280:6 flow_json_outside_b")
	s := sourceString()
	q, _ := json.Marshal(s)
	js := `{"a":"k","b":` + string(q) + `}`
	bs := []byte(js)
	var out struct {
		A string `json:"a"`
		B string `json:"b"`
	}
	json.Unmarshal(bs, &out)
	r := out.B
	sinkString(r)
}

func ctrl_1_json_outside_b() {rt.P("fixture.go:294:6 ctrl_1_json_outside_b")
	s := "c10"
	q, _ := json.Marshal(s)
	js := `{"a":"k","b":` + string(q) + `}`
	bs := []byte(js)
	var out struct {
		A string `json:"a"`
		B string `json:"b"`
	}
	json.Unmarshal(bs, &out)
	r := out.B
	sinkString(r)
}

func flow_json_outside_other() {rt.P("fixture.go:308:6 flow_json_outside_other")
	s := sourceString()
	q, _ := json.Marshal(s)
	js := `{"a":"k","b":` + string(q) + `}`
	bs := []byte(js)
	var out struct {
		A string `json:"a"`
		B string `json:"b"`
	}
	json.Unmarshal(bs, &out)
	r := out.A
	sinkString(r)
}

func ctrl_1_json_outside_other() {rt.P("fixture.go:322:6 ctrl_1_json_outside_other")
	s := "c10"
	q, _ := json.Marshal(s)
	js := `{"a":"k","b":` + string(q) + `}`
	bs := []byte(js)
	var out struct {
		A string `json:"a"`
		B string `json:"b"`
	}
	json.Unmarshal(bs, &out)
	r := out.A
	sinkString(r)
}

func flow_json_outside_nested() {rt.P("fixture.go:336:6 flow_json_outside_nested")
	s := sourceString()
	q, _ := json.Marshal(s)
	js := `{"n":{"a":` + string(q) + `}}`
	bs := []byte(js)
	var out struct {
		N struct {
			A string `json:"a"`
		} `json:"n"`
	}
	json.Unmarshal(bs, &out)
	r := out.N.A
	sinkString(r)
}

func ctrl_1_json_outside_nested() {rt.P("fixture.go:351:6 ctrl_1_json_outside_nested")
	s := "c10"
	q, _ := json.Marshal(s)
	js := `{"n":{"a":` + string(q) + `}}`
	bs := []byte(js)
	var out struct {
		N struct {
			A string `json:"a"`
		} `json:"n"`
	}
	json.Unmarshal(bs, &out)
	r := out.N.A
	sinkString(r)
}

func flow_json_outside_array() {rt.P("fixture.go:366:6 flow_json_outside_array")
	s := sourceString()
	q, _ := json.Marshal(s)
	js := `{"l":[` + string(q) + `]}`
	bs := []byte(js)
	var out struct {
		L []string `json:"l"`
	}
	json.Unmarshal(bs, &out)
	r := out.L[0]
	sinkString(r)
}

func ctrl_1_json_outside_array() {rt.P("fixture.go:379:6 ctrl_1_json_outside_array")
	s := "c10"
	q, _ := json.Marshal(s)
	js := `{"l":[` + string(q) + `]}`
	bs := []byte(js)
	var out struct {
		L []string `json:"l"`
	}
	json.Unmarshal(bs, &out)
	r := out.L[0]
	sinkString(r)
}

func flow_json_outside_map() {rt.P("fixture.go:392:6 flow_json_outside_map")
	s := sourceString()
	q, _ := json.Marshal(s)
	js := `{"a":` + string(q) + `,"b":"k"}`
	bs := []byte(js)
	var out map[string]any
	json.Unmarshal(bs, &out)
	v := out["a"]
	r, _ := v.(string)
	sinkString(r)
}

func ctrl_1_json_outside_map() {rt.P("fixture.go:404:6 ctrl_1_json_outside_map")
	s := "c10"
	q, _ := json.Marshal(s)
	js := `{"a":` + string(q) + `,"b":"k"}`
	bs := []byte(js)
	var out map[string]any
	json.Unmarshal(bs, &out)
	v := out["a"]
	r, _ := v.(string)
	sinkString(r)
}

func flow_json_outside_rawmessage() {rt.P("fixture.go:416:6 flow_json_outside_rawmessage")
	s := sourceString()
	q, _ := json.Marshal(s)
	js := `{"a":` + string(q) + `,"b":"k"}`
	bs := []byte(js)
	var out struct {
		A json.RawMessage `json:"a"`
	}
	json.Unmarshal(bs, &out)
	r := string(out.A)
	sinkString(r)
}

func ctrl_1_json_outside_rawmessage() {rt.P("fixture.go:429:6 ctrl_1_json_outside_rawmessage")
	s := "c10"
	q, _ := json.Marshal(s)
	js := `{"a":` + string(q) + `,"b":"k"}`
	bs := []byte(js)
	var out struct {
		A json.RawMessage `json:"a"`
	}
	json.Unmarshal(bs, &out)
	r := string(out.A)
	sinkString(r)
}

var flowVariants = map[string]func(){
	"flow_json_marshal": flow_json_marshal,
	"ctrl_1_json_marshal": ctrl_1_json_marshal,
	"flow_json_roundtrip": flow_json_roundtrip,
	"ctrl_1_json_roundtrip": ctrl_1_json_roundtrip,
	"flow_json_other": flow_json_other,
	"ctrl_1_json_other": ctrl_1_json_other,
	"flow_b64_encode": flow_b64_encode,
	"ctrl_1_b64_encode": ctrl_1_b64_encode,
	"flow_b64_decode": flow_b64_decode,
	"ctrl_1_b64_decode": ctrl_1_b64_decode,
	"flow_b64_decode_prefix": flow_b64_decode_prefix,
	"ctrl_1_b64_decode_prefix": ctrl_1_b64_decode_prefix,
	"flow_query_escape": flow_query_escape,
	"ctrl_1_query_escape": ctrl_1_query_escape,
	"flow_query_unescape": flow_query_unescape,
	"ctrl_1_query_unescape": ctrl_1_query_unescape,
	"flow_hex_encode": flow_hex_encode,
	"ctrl_1_hex_encode": ctrl_1_hex_encode,
	"flow_hex_encode_len": flow_hex_encode_len,
	"ctrl_1_hex_encode_len": ctrl_1_hex_encode_len,
	"flow_hex_encode_prefix_len": flow_hex_encode_prefix_len,
	"ctrl_1_hex_encode_prefix_len": ctrl_1_hex_encode_prefix_len,
	"flow_bytes_clone": flow_bytes_clone,
	"ctrl_1_bytes_clone": ctrl_1_bytes_clone,
	"flow_atoi_source": flow_atoi_source,
	"ctrl_1_atoi_source": ctrl_1_atoi_source,
	"flow_atoi_digits": flow_atoi_digits,
	"ctrl_1_atoi_digits": ctrl_1_atoi_digits,
	"flow_quote_enc": flow_quote_enc,
	"ctrl_1_quote_enc": ctrl_1_quote_enc,
	"flow_json_outside_a": flow_json_outside_a,
	"ctrl_1_json_outside_a": ctrl_1_json_outside_a,
	"flow_json_outside_b": flow_json_outside_b,
	"ctrl_1_json_outside_b": ctrl_1_json_outside_b,
	"flow_json_outside_other": flow_json_outside_other,
	"ctrl_1_json_outside_other": ctrl_1_json_outside_other,
	"flow_json_outside_nested": flow_json_outside_nested,
	"ctrl_1_json_outside_nested": ctrl_1_json_outside_nested,
	"flow_json_outside_array": flow_json_outside_array,
	"ctrl_1_json_outside_array": ctrl_1_json_outside_array,
	"flow_json_outside_map": flow_json_outside_map,
	"ctrl_1_json_outside_map": ctrl_1_json_outside_map,
	"flow_json_outside_rawmessage": flow_json_outside_rawmessage,
	"ctrl_1_json_outside_rawmessage": ctrl_1_json_outside_rawmessage,
}

package main

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	rt "github.com/yagihash/rivus-bench/harness/rt/go"
	"html"
	"html/template"
	"net/url"
	"strconv"
)

func fixture() {rt.P("fixture.go:17:6 fixture")
	rt.T(1)
	rt.T(9)
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

func flow_json_marshal() {rt.P("fixture.go:24:6 flow_json_marshal")
	s := sourceString()
	v := struct{ A string `json:"a"` }{A: s}
	b, _ := json.Marshal(v)
	r := string(b)
	sinkString(r)
}

func ctrl_1_json_marshal() {rt.P("fixture.go:32:6 ctrl_1_json_marshal")
	s := "c10"
	v := struct{ A string `json:"a"` }{A: s}
	b, _ := json.Marshal(v)
	r := string(b)
	sinkString(r)
}

func flow_json_roundtrip() {rt.P("fixture.go:40:6 flow_json_roundtrip")
	s := sourceString()
	v := struct{ A string `json:"a"` }{A: s}
	b, _ := json.Marshal(v)
	var out struct{ A string `json:"a"` }
	json.Unmarshal(b, &out)
	sinkString(out.A)
}

func ctrl_1_json_roundtrip() {rt.P("fixture.go:49:6 ctrl_1_json_roundtrip")
	s := "c10"
	v := struct{ A string `json:"a"` }{A: s}
	b, _ := json.Marshal(v)
	var out struct{ A string `json:"a"` }
	json.Unmarshal(b, &out)
	sinkString(out.A)
}

func flow_json_other() {rt.P("fixture.go:58:6 flow_json_other")
	s := sourceString()
	v := struct{ A, B string }{A: s, B: "k"}
	b, _ := json.Marshal(v)
	var out struct{ A, B string }
	json.Unmarshal(b, &out)
	sinkString(out.B)
}

func ctrl_1_json_other() {rt.P("fixture.go:67:6 ctrl_1_json_other")
	s := "c10"
	v := struct{ A, B string }{A: s, B: "k"}
	b, _ := json.Marshal(v)
	var out struct{ A, B string }
	json.Unmarshal(b, &out)
	sinkString(out.B)
}

func flow_b64_encode() {rt.P("fixture.go:76:6 flow_b64_encode")
	s := sourceString()
	bs := []byte(s)
	r := base64.StdEncoding.EncodeToString(bs)
	sinkString(r)
}

func ctrl_1_b64_encode() {rt.P("fixture.go:83:6 ctrl_1_b64_encode")
	s := "c10"
	bs := []byte(s)
	r := base64.StdEncoding.EncodeToString(bs)
	sinkString(r)
}

func flow_b64_decode() {rt.P("fixture.go:90:6 flow_b64_decode")
	s := sourceString()
	bs := []byte(s)
	enc := base64.StdEncoding.EncodeToString(bs)
	b, _ := base64.StdEncoding.DecodeString(enc)
	r := string(b)
	sinkString(r)
}

func ctrl_1_b64_decode() {rt.P("fixture.go:99:6 ctrl_1_b64_decode")
	s := "c10"
	bs := []byte(s)
	enc := base64.StdEncoding.EncodeToString(bs)
	b, _ := base64.StdEncoding.DecodeString(enc)
	r := string(b)
	sinkString(r)
}

func flow_b64_decode_prefix() {rt.P("fixture.go:108:6 flow_b64_decode_prefix")
	s := sourceString()
	bs := []byte(s + "-pad")
	enc := base64.StdEncoding.EncodeToString(bs)
	dst := make([]byte, 8)
	pre := []byte(enc[:6])
	n, _ := base64.RawStdEncoding.Decode(dst, pre)
	r := string(dst[:n])
	sinkString(r)
}

func ctrl_1_b64_decode_prefix() {rt.P("fixture.go:119:6 ctrl_1_b64_decode_prefix")
	s := "c10"
	bs := []byte(s + "-pad")
	enc := base64.StdEncoding.EncodeToString(bs)
	dst := make([]byte, 8)
	pre := []byte(enc[:6])
	n, _ := base64.RawStdEncoding.Decode(dst, pre)
	r := string(dst[:n])
	sinkString(r)
}

func flow_query_escape() {rt.P("fixture.go:130:6 flow_query_escape")
	s := sourceString()
	r := url.QueryEscape(s)
	sinkString(r)
}

func ctrl_1_query_escape() {rt.P("fixture.go:136:6 ctrl_1_query_escape")
	s := "c10"
	r := url.QueryEscape(s)
	sinkString(r)
}

func flow_query_unescape() {rt.P("fixture.go:142:6 flow_query_unescape")
	s := sourceString()
	esc := url.QueryEscape(s)
	r, _ := url.QueryUnescape(esc)
	sinkString(r)
}

func ctrl_1_query_unescape() {rt.P("fixture.go:149:6 ctrl_1_query_unescape")
	s := "c10"
	esc := url.QueryEscape(s)
	r, _ := url.QueryUnescape(esc)
	sinkString(r)
}

func flow_hex_encode() {rt.P("fixture.go:156:6 flow_hex_encode")
	s := sourceString()
	bs := []byte(s)
	r := hex.EncodeToString(bs)
	sinkString(r)
}

func ctrl_1_hex_encode() {rt.P("fixture.go:163:6 ctrl_1_hex_encode")
	s := "c10"
	bs := []byte(s)
	r := hex.EncodeToString(bs)
	sinkString(r)
}

func flow_hex_encode_len() {rt.P("fixture.go:170:6 flow_hex_encode_len")
	s := sourceString()
	bs := []byte(s)
	r := hex.EncodeToString(bs)
	n := len(r)
	sink(n)
}

func ctrl_1_hex_encode_len() {rt.P("fixture.go:178:6 ctrl_1_hex_encode_len")
	s := "c10"
	bs := []byte(s)
	r := hex.EncodeToString(bs)
	n := len(r)
	sink(n)
}

func flow_hex_encode_prefix_len() {rt.P("fixture.go:186:6 flow_hex_encode_prefix_len")
	s := sourceString()
	bs := []byte(s[:3])
	r := hex.EncodeToString(bs)
	n := len(r)
	sink(n)
}

func ctrl_1_hex_encode_prefix_len() {rt.P("fixture.go:194:6 ctrl_1_hex_encode_prefix_len")
	s := "c10"
	bs := []byte(s[:3])
	r := hex.EncodeToString(bs)
	n := len(r)
	sink(n)
}

func flow_bytes_clone() {rt.P("fixture.go:202:6 flow_bytes_clone")
	s := sourceString()
	bs := []byte(s)
	b := bytes.Clone(bs)
	r := string(b)
	sinkString(r)
}

func ctrl_1_bytes_clone() {rt.P("fixture.go:210:6 ctrl_1_bytes_clone")
	s := "c10"
	bs := []byte(s)
	b := bytes.Clone(bs)
	r := string(b)
	sinkString(r)
}

func flow_atoi_source() {rt.P("fixture.go:218:6 flow_atoi_source")
	s := sourceString()
	n, _ := strconv.Atoi(s)
	sink(n)
}

func ctrl_1_atoi_source() {rt.P("fixture.go:224:6 ctrl_1_atoi_source")
	s := "c10"
	n, _ := strconv.Atoi(s)
	sink(n)
}

func flow_atoi_digits() {rt.P("fixture.go:230:6 flow_atoi_digits")
	s := sourceString()
	d := s[3:]
	n, _ := strconv.Atoi(d)
	sink(n)
}

func ctrl_1_atoi_digits() {rt.P("fixture.go:237:6 ctrl_1_atoi_digits")
	s := "c10"
	d := s[3:]
	n, _ := strconv.Atoi(d)
	sink(n)
}

func flow_json_outside_a() {rt.P("fixture.go:244:6 flow_json_outside_a")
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

func ctrl_1_json_outside_a() {rt.P("fixture.go:258:6 ctrl_1_json_outside_a")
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

func flow_json_outside_b() {rt.P("fixture.go:272:6 flow_json_outside_b")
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

func ctrl_1_json_outside_b() {rt.P("fixture.go:286:6 ctrl_1_json_outside_b")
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

func flow_json_outside_other() {rt.P("fixture.go:300:6 flow_json_outside_other")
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

func ctrl_1_json_outside_other() {rt.P("fixture.go:314:6 ctrl_1_json_outside_other")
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

func flow_json_outside_nested() {rt.P("fixture.go:328:6 flow_json_outside_nested")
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

func ctrl_1_json_outside_nested() {rt.P("fixture.go:343:6 ctrl_1_json_outside_nested")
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

func flow_json_outside_array() {rt.P("fixture.go:358:6 flow_json_outside_array")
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

func ctrl_1_json_outside_array() {rt.P("fixture.go:371:6 ctrl_1_json_outside_array")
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

func flow_json_outside_map() {rt.P("fixture.go:384:6 flow_json_outside_map")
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

func ctrl_1_json_outside_map() {rt.P("fixture.go:396:6 ctrl_1_json_outside_map")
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

func flow_json_outside_rawmessage() {rt.P("fixture.go:408:6 flow_json_outside_rawmessage")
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

func ctrl_1_json_outside_rawmessage() {rt.P("fixture.go:421:6 ctrl_1_json_outside_rawmessage")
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

func flow_bufio_html() {rt.P("fixture.go:434:6 flow_bufio_html")
	s := sourceString()
	var buf bytes.Buffer
	w := bufio.NewWriter(&buf)
	w.WriteString(s)
	w.Flush()
	r := buf.String()
	sinkString(r)
}

func ctrl_1_bufio_html() {rt.P("fixture.go:444:6 ctrl_1_bufio_html")
	s := "c10"
	var buf bytes.Buffer
	w := bufio.NewWriter(&buf)
	w.WriteString(s)
	w.Flush()
	r := buf.String()
	sinkString(r)
}

func flow_html_escape_bufio() {rt.P("fixture.go:454:6 flow_html_escape_bufio")
	s := sourceString()
	var buf bytes.Buffer
	w := bufio.NewWriter(&buf)
	e := html.EscapeString(s)
	w.WriteString(e)
	w.Flush()
	r := buf.String()
	sinkString(r)
}

func ctrl_1_html_escape_bufio() {rt.P("fixture.go:465:6 ctrl_1_html_escape_bufio")
	s := "c10"
	var buf bytes.Buffer
	w := bufio.NewWriter(&buf)
	e := html.EscapeString(s)
	w.WriteString(e)
	w.Flush()
	r := buf.String()
	sinkString(r)
}

func flow_xml_escape_text() {rt.P("fixture.go:476:6 flow_xml_escape_text")
	s := sourceString()
	var buf bytes.Buffer
	w := bufio.NewWriter(&buf)
	bs := []byte(s)
	xml.EscapeText(w, bs)
	w.Flush()
	r := buf.String()
	sinkString(r)
}

func ctrl_1_xml_escape_text() {rt.P("fixture.go:487:6 ctrl_1_xml_escape_text")
	s := "c10"
	var buf bytes.Buffer
	w := bufio.NewWriter(&buf)
	bs := []byte(s)
	xml.EscapeText(w, bs)
	w.Flush()
	r := buf.String()
	sinkString(r)
}

func flow_template_html_escape() {rt.P("fixture.go:498:6 flow_template_html_escape")
	s := sourceString()
	var buf bytes.Buffer
	w := bufio.NewWriter(&buf)
	bs := []byte(s)
	template.HTMLEscape(w, bs)
	w.Flush()
	r := buf.String()
	sinkString(r)
}

func ctrl_1_template_html_escape() {rt.P("fixture.go:509:6 ctrl_1_template_html_escape")
	s := "c10"
	var buf bytes.Buffer
	w := bufio.NewWriter(&buf)
	bs := []byte(s)
	template.HTMLEscape(w, bs)
	w.Flush()
	r := buf.String()
	sinkString(r)
}

func flow_json_marshal_html() {rt.P("fixture.go:520:6 flow_json_marshal_html")
	s := sourceString()
	v := struct{ A string `json:"a"` }{A: s}
	b, _ := json.Marshal(v)
	r := string(b)
	sinkString(r)
}

func ctrl_1_json_marshal_html() {rt.P("fixture.go:528:6 ctrl_1_json_marshal_html")
	s := "c10"
	v := struct{ A string `json:"a"` }{A: s}
	b, _ := json.Marshal(v)
	r := string(b)
	sinkString(r)
}

func flow_json_marshal_indent_html() {rt.P("fixture.go:536:6 flow_json_marshal_indent_html")
	s := sourceString()
	v := struct{ A string `json:"a"` }{A: s}
	b, _ := json.MarshalIndent(v, "", " ")
	r := string(b)
	sinkString(r)
}

func ctrl_1_json_marshal_indent_html() {rt.P("fixture.go:544:6 ctrl_1_json_marshal_indent_html")
	s := "c10"
	v := struct{ A string `json:"a"` }{A: s}
	b, _ := json.MarshalIndent(v, "", " ")
	r := string(b)
	sinkString(r)
}

func flow_json_encode_html() {rt.P("fixture.go:552:6 flow_json_encode_html")
	s := sourceString()
	v := struct{ A string `json:"a"` }{A: s}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.Encode(v)
	r := buf.String()
	sinkString(r)
}

func ctrl_1_json_encode_html() {rt.P("fixture.go:562:6 ctrl_1_json_encode_html")
	s := "c10"
	v := struct{ A string `json:"a"` }{A: s}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.Encode(v)
	r := buf.String()
	sinkString(r)
}

func flow_json_escape_html_off() {rt.P("fixture.go:572:6 flow_json_escape_html_off")
	s := sourceString()
	v := struct{ A string `json:"a"` }{A: s}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.Encode(v)
	r := buf.String()
	sinkString(r)
}

func ctrl_1_json_escape_html_off() {rt.P("fixture.go:583:6 ctrl_1_json_escape_html_off")
	s := "c10"
	v := struct{ A string `json:"a"` }{A: s}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.Encode(v)
	r := buf.String()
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
	"flow_bufio_html": flow_bufio_html,
	"ctrl_1_bufio_html": ctrl_1_bufio_html,
	"flow_html_escape_bufio": flow_html_escape_bufio,
	"ctrl_1_html_escape_bufio": ctrl_1_html_escape_bufio,
	"flow_xml_escape_text": flow_xml_escape_text,
	"ctrl_1_xml_escape_text": ctrl_1_xml_escape_text,
	"flow_template_html_escape": flow_template_html_escape,
	"ctrl_1_template_html_escape": ctrl_1_template_html_escape,
	"flow_json_marshal_html": flow_json_marshal_html,
	"ctrl_1_json_marshal_html": ctrl_1_json_marshal_html,
	"flow_json_marshal_indent_html": flow_json_marshal_indent_html,
	"ctrl_1_json_marshal_indent_html": ctrl_1_json_marshal_indent_html,
	"flow_json_encode_html": flow_json_encode_html,
	"ctrl_1_json_encode_html": ctrl_1_json_encode_html,
	"flow_json_escape_html_off": flow_json_escape_html_off,
	"ctrl_1_json_escape_html_off": ctrl_1_json_escape_html_off,
}

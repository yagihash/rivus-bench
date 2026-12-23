package truth

import (
	"strings"
	"testing"
)

const dartStringEntry = `[{"row": "IfStatement", "slots": ["A", "B", "U", "SINK"], "control": "U",
  "body": ["var u = {U};", "var x = {B};", "var a = {A};", "if (d()) {", "  x = a;", "}", "{SINK}(x);", "u.toString();"],
  "flows": [{"id": "then", "from": "A", "to": "SINK", "via": "assign", "implicit": false, "type": "string"}]}]`

// The Dart driver runs a string variant, and the shared run check judges its string sink (§4.3).
func TestDartStringFlowCheck(t *testing.T) {
	files, err := Take(dartFlowRoot(t, dartStringEntry), DartLang)
	if err != nil {
		t.Fatal(err)
	}
	got := string(files["ifstatement.flow.jsonl"])
	for _, w := range []string{`"func":"ctrl_1"`, `"func":"flow_then"`, `"flow":true`, `"type":"string"`} {
		if !strings.Contains(got, w) {
			t.Errorf("flow lines lack %s:\n%s", w, got)
		}
	}
}

// A string variant whose sink is fed a constant fails the take, and so does a control whose sink changes.
func TestDartStringFlowCheckFails(t *testing.T) {
	bad := strings.Replace(dartStringEntry, `"{SINK}(x);"`, `"{SINK}('k');", "x.toString();"`, 1)
	_, err := Take(dartFlowRoot(t, bad), DartLang)
	if err == nil || !strings.Contains(err.Error(), "flow_then is a flow but the sink's value never changes") {
		t.Errorf("want the constant string sink reported, got %v", err)
	}
	leaky := strings.Replace(dartStringEntry, `"{SINK}(x);"`, `"x = u;", "{SINK}(x);"`, 1)
	_, err = Take(dartFlowRoot(t, leaky), DartLang)
	if err == nil || !strings.Contains(err.Error(), "ctrl_1 is a control but the sink's value changes") {
		t.Errorf("want the leaking control reported, got %v", err)
	}
}

const dartSelectorEntry = `[{"row": "IfStatement", "slots": ["A", "B", "S", "U", "SINK"], "control": "U", "int_slots": ["S"],
  "body": ["{TYPE} z = {ZERO};", "var x = {A};", "var y = {B};", "var u = {U};", "u.toString();", "if ({S} >= 0) {", "  x = y;", "}", "x += z;", "{SINK}(x);"],
  "flows": [
    {"id": "then", "from": "B", "to": "SINK", "via": "assign", "implicit": false, "type": "string"},
    {"id": "sel", "from": "S", "to": "SINK", "via": "control", "implicit": true, "type": "int", "sink_type": "string"}]}]`

const dartCompareEntry = `[{"row": "IfStatement", "slots": ["A", "U", "SINK"], "control": "U",
  "body": ["var a = {A};", "var u = {U};", "u.toString();", "var r = 0;", "if (a.length > 5) {", "  r = 1;", "}", "{SINK}(r);"],
  "flows": [{"id": "len", "from": "A", "to": "SINK", "via": "compare", "implicit": true, "type": "string", "sink_type": "int"}]}]`

func TestDartStringSelectorAndSinkType(t *testing.T) {
	files, err := Take(dartFlowRoot(t, dartSelectorEntry), DartLang)
	if err != nil {
		t.Fatal(err)
	}
	got := string(files["ifstatement.flow.jsonl"])
	if !strings.Contains(got, `"id":"sel"`) || strings.Count(got, `"sink_type":"string"`) != 1 || !strings.Contains(got, `"type":"int"`) {
		t.Errorf("the selector flow is int with a string sink, written once:\n%s", got)
	}
	files, err = Take(dartFlowRoot(t, dartCompareEntry), DartLang)
	if err != nil {
		t.Fatal(err)
	}
	got = string(files["ifstatement.flow.jsonl"])
	if strings.Count(got, `"sink_type":"int"`) != 2 || strings.Count(got, `"type":"string"`) != 2 {
		t.Errorf("a string source with an int sink:\n%s", got)
	}
	bad := strings.Replace(dartCompareEntry, `a.length > 5`, `a.length > 0`, 1)
	if _, err := Take(dartFlowRoot(t, bad), DartLang); err == nil || !strings.Contains(err.Error(), "flow_len is a flow but the sink's value never changes") {
		t.Errorf("want the unchanging int sink reported, got %v", err)
	}
}

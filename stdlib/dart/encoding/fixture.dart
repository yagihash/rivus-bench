import 'package:rivus_bench_rt/rt.dart';
import 'dart:convert';

void fixture() {
  p('fixture.dart:4:6 fixture');
  t(1);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_json_encode() {
  p('fixture.dart:12:6 flow_json_encode');
  var s = sourceString();
  var r = jsonEncode({'a': s});
  sinkString(r);
}

void ctrl_1_json_encode() {
  p('fixture.dart:19:6 ctrl_1_json_encode');
  var s = "c10";
  var r = jsonEncode({'a': s});
  sinkString(r);
}

void flow_json_roundtrip() {
  p('fixture.dart:26:6 flow_json_roundtrip');
  var s = sourceString();
  var e = jsonEncode({'a': s});
  var m = jsonDecode(e) as Map;
  sinkString(m['a'] as String);
}

void ctrl_1_json_roundtrip() {
  p('fixture.dart:34:6 ctrl_1_json_roundtrip');
  var s = "c10";
  var e = jsonEncode({'a': s});
  var m = jsonDecode(e) as Map;
  sinkString(m['a'] as String);
}

void flow_json_other() {
  p('fixture.dart:42:6 flow_json_other');
  var s = sourceString();
  var e = jsonEncode({'a': s, 'b': 'k'});
  var m = jsonDecode(e) as Map;
  sinkString(m['b'] as String);
}

void ctrl_1_json_other() {
  p('fixture.dart:50:6 ctrl_1_json_other');
  var s = "c10";
  var e = jsonEncode({'a': s, 'b': 'k'});
  var m = jsonDecode(e) as Map;
  sinkString(m['b'] as String);
}

void flow_b64_encode() {
  p('fixture.dart:58:6 flow_b64_encode');
  var s = sourceString();
  var bs = utf8.encode(s);
  var r = base64Encode(bs);
  sinkString(r);
}

void ctrl_1_b64_encode() {
  p('fixture.dart:66:6 ctrl_1_b64_encode');
  var s = "c10";
  var bs = utf8.encode(s);
  var r = base64Encode(bs);
  sinkString(r);
}

void flow_b64_decode() {
  p('fixture.dart:74:6 flow_b64_decode');
  var s = sourceString();
  var bs = utf8.encode(s);
  var enc = base64Encode(bs);
  var back = base64Decode(enc);
  var r = utf8.decode(back);
  sinkString(r);
}

void ctrl_1_b64_decode() {
  p('fixture.dart:84:6 ctrl_1_b64_decode');
  var s = "c10";
  var bs = utf8.encode(s);
  var enc = base64Encode(bs);
  var back = base64Decode(enc);
  var r = utf8.decode(back);
  sinkString(r);
}

void flow_b64_decode_prefix() {
  p('fixture.dart:94:6 flow_b64_decode_prefix');
  var s = sourceString();
  var bs = utf8.encode('${s}-pad');
  var enc = base64Encode(bs);
  var pre = enc.substring(0, 8);
  var back = base64Decode(pre);
  var head = back.sublist(0, 4);
  var r = utf8.decode(head);
  sinkString(r);
}

void ctrl_1_b64_decode_prefix() {
  p('fixture.dart:106:6 ctrl_1_b64_decode_prefix');
  var s = "c10";
  var bs = utf8.encode('${s}-pad');
  var enc = base64Encode(bs);
  var pre = enc.substring(0, 8);
  var back = base64Decode(pre);
  var head = back.sublist(0, 4);
  var r = utf8.decode(head);
  sinkString(r);
}

void flow_encode_component() {
  p('fixture.dart:118:6 flow_encode_component');
  var s = sourceString();
  var r = Uri.encodeComponent(s);
  sinkString(r);
}

void ctrl_1_encode_component() {
  p('fixture.dart:125:6 ctrl_1_encode_component');
  var s = "c10";
  var r = Uri.encodeComponent(s);
  sinkString(r);
}

void flow_decode_component() {
  p('fixture.dart:132:6 flow_decode_component');
  var s = sourceString();
  var esc = Uri.encodeComponent(s);
  var r = Uri.decodeComponent(esc);
  sinkString(r);
}

void ctrl_1_decode_component() {
  p('fixture.dart:140:6 ctrl_1_decode_component');
  var s = "c10";
  var esc = Uri.encodeComponent(s);
  var r = Uri.decodeComponent(esc);
  sinkString(r);
}

void flow_hex_encode() {
  p('fixture.dart:148:6 flow_hex_encode');
  var s = sourceString();
  var r = '';
  for (var c in s.codeUnits) {
    var h = c.toRadixString(16);
    r += h.padLeft(2, '0');
  }
  sinkString(r);
}

void ctrl_1_hex_encode() {
  p('fixture.dart:159:6 ctrl_1_hex_encode');
  var s = "c10";
  var r = '';
  for (var c in s.codeUnits) {
    var h = c.toRadixString(16);
    r += h.padLeft(2, '0');
  }
  sinkString(r);
}

void flow_hex_encode_len() {
  p('fixture.dart:170:6 flow_hex_encode_len');
  var s = sourceString();
  var r = '';
  for (var c in s.codeUnits) {
    var h = c.toRadixString(16);
    r += h.padLeft(2, '0');
  }
  var n = r.length;
  sink(n);
}

void ctrl_1_hex_encode_len() {
  p('fixture.dart:182:6 ctrl_1_hex_encode_len');
  var s = "c10";
  var r = '';
  for (var c in s.codeUnits) {
    var h = c.toRadixString(16);
    r += h.padLeft(2, '0');
  }
  var n = r.length;
  sink(n);
}

void flow_hex_encode_prefix_len() {
  p('fixture.dart:194:6 flow_hex_encode_prefix_len');
  var s = sourceString();
  var h3 = s.substring(0, 3);
  var r = '';
  for (var c in h3.codeUnits) {
    var h = c.toRadixString(16);
    r += h.padLeft(2, '0');
  }
  var n = r.length;
  sink(n);
}

void ctrl_1_hex_encode_prefix_len() {
  p('fixture.dart:207:6 ctrl_1_hex_encode_prefix_len');
  var s = "c10";
  var h3 = s.substring(0, 3);
  var r = '';
  for (var c in h3.codeUnits) {
    var h = c.toRadixString(16);
    r += h.padLeft(2, '0');
  }
  var n = r.length;
  sink(n);
}

void flow_utf8_encode() {
  p('fixture.dart:220:6 flow_utf8_encode');
  var s = sourceString();
  var bs = utf8.encode(s);
  var r = utf8.decode(bs);
  sinkString(r);
}

void ctrl_1_utf8_encode() {
  p('fixture.dart:228:6 ctrl_1_utf8_encode');
  var s = "c10";
  var bs = utf8.encode(s);
  var r = utf8.decode(bs);
  sinkString(r);
}

void flow_utf8_decode() {
  p('fixture.dart:236:6 flow_utf8_decode');
  var s = sourceString();
  var bs = utf8.encode(s);
  var r = utf8.decode(bs);
  sinkString(r);
}

void ctrl_1_utf8_decode() {
  p('fixture.dart:244:6 ctrl_1_utf8_decode');
  var s = "c10";
  var bs = utf8.encode(s);
  var r = utf8.decode(bs);
  sinkString(r);
}

void flow_try_parse_source() {
  p('fixture.dart:252:6 flow_try_parse_source');
  var s = sourceString();
  var n = int.tryParse(s) ?? 0;
  sink(n);
}

void ctrl_1_try_parse_source() {
  p('fixture.dart:259:6 ctrl_1_try_parse_source');
  var s = "c10";
  var n = int.tryParse(s) ?? 0;
  sink(n);
}

void flow_parse_digits() {
  p('fixture.dart:266:6 flow_parse_digits');
  var s = sourceString();
  var d = s.substring(3);
  var n = int.tryParse(d) ?? 0;
  sink(n);
}

void ctrl_1_parse_digits() {
  p('fixture.dart:274:6 ctrl_1_parse_digits');
  var s = "c10";
  var d = s.substring(3);
  var n = int.tryParse(d) ?? 0;
  sink(n);
}

void flow_code_unit_at() {
  p('fixture.dart:282:6 flow_code_unit_at');
  var s = sourceString();
  var n = s.codeUnitAt(s.length - 1);
  sink(n);
}

void ctrl_1_code_unit_at() {
  p('fixture.dart:289:6 ctrl_1_code_unit_at');
  var s = "c10";
  var n = s.codeUnitAt(s.length - 1);
  sink(n);
}

class Joflow_json_outside_a {
  final String a;
  final String b;
  Joflow_json_outside_a(this.a, this.b);
  factory Joflow_json_outside_a.fromJson(Map<String, dynamic> j) {
    p('fixture.dart:300:33 Joflow_json_outside_a.fromJson');
    return Joflow_json_outside_a(j['a'] as String, j['b'] as String);
  }
}

void flow_json_outside_a() {
  p('fixture.dart:306:6 flow_json_outside_a');
  var s = sourceString();
  var q = jsonEncode(s);
  var js = '{"a":$q,"b":"k"}';
  var d = jsonDecode(js);
  var m = d as Map<String, dynamic>;
  var o = Joflow_json_outside_a.fromJson(m);
  var r = o.a;
  sinkString(r);
}

class Joctrl_1_json_outside_a {
  final String a;
  final String b;
  Joctrl_1_json_outside_a(this.a, this.b);
  factory Joctrl_1_json_outside_a.fromJson(Map<String, dynamic> j) {
    p('fixture.dart:322:35 Joctrl_1_json_outside_a.fromJson');
    return Joctrl_1_json_outside_a(j['a'] as String, j['b'] as String);
  }
}

void ctrl_1_json_outside_a() {
  p('fixture.dart:328:6 ctrl_1_json_outside_a');
  var s = "c10";
  var q = jsonEncode(s);
  var js = '{"a":$q,"b":"k"}';
  var d = jsonDecode(js);
  var m = d as Map<String, dynamic>;
  var o = Joctrl_1_json_outside_a.fromJson(m);
  var r = o.a;
  sinkString(r);
}

class Joflow_json_outside_b {
  final String a;
  final String b;
  Joflow_json_outside_b(this.a, this.b);
  factory Joflow_json_outside_b.fromJson(Map<String, dynamic> j) {
    p('fixture.dart:344:33 Joflow_json_outside_b.fromJson');
    return Joflow_json_outside_b(j['a'] as String, j['b'] as String);
  }
}

void flow_json_outside_b() {
  p('fixture.dart:350:6 flow_json_outside_b');
  var s = sourceString();
  var q = jsonEncode(s);
  var js = '{"a":"k","b":$q}';
  var d = jsonDecode(js);
  var m = d as Map<String, dynamic>;
  var o = Joflow_json_outside_b.fromJson(m);
  var r = o.b;
  sinkString(r);
}

class Joctrl_1_json_outside_b {
  final String a;
  final String b;
  Joctrl_1_json_outside_b(this.a, this.b);
  factory Joctrl_1_json_outside_b.fromJson(Map<String, dynamic> j) {
    p('fixture.dart:366:35 Joctrl_1_json_outside_b.fromJson');
    return Joctrl_1_json_outside_b(j['a'] as String, j['b'] as String);
  }
}

void ctrl_1_json_outside_b() {
  p('fixture.dart:372:6 ctrl_1_json_outside_b');
  var s = "c10";
  var q = jsonEncode(s);
  var js = '{"a":"k","b":$q}';
  var d = jsonDecode(js);
  var m = d as Map<String, dynamic>;
  var o = Joctrl_1_json_outside_b.fromJson(m);
  var r = o.b;
  sinkString(r);
}

class Joflow_json_outside_other {
  final String a;
  final String b;
  Joflow_json_outside_other(this.a, this.b);
  factory Joflow_json_outside_other.fromJson(Map<String, dynamic> j) {
    p('fixture.dart:388:37 Joflow_json_outside_other.fromJson');
    return Joflow_json_outside_other(j['a'] as String, j['b'] as String);
  }
}

void flow_json_outside_other() {
  p('fixture.dart:394:6 flow_json_outside_other');
  var s = sourceString();
  var q = jsonEncode(s);
  var js = '{"a":"k","b":$q}';
  var d = jsonDecode(js);
  var m = d as Map<String, dynamic>;
  var o = Joflow_json_outside_other.fromJson(m);
  var r = o.a;
  sinkString(r);
}

class Joctrl_1_json_outside_other {
  final String a;
  final String b;
  Joctrl_1_json_outside_other(this.a, this.b);
  factory Joctrl_1_json_outside_other.fromJson(Map<String, dynamic> j) {
    p('fixture.dart:410:39 Joctrl_1_json_outside_other.fromJson');
    return Joctrl_1_json_outside_other(j['a'] as String, j['b'] as String);
  }
}

void ctrl_1_json_outside_other() {
  p('fixture.dart:416:6 ctrl_1_json_outside_other');
  var s = "c10";
  var q = jsonEncode(s);
  var js = '{"a":"k","b":$q}';
  var d = jsonDecode(js);
  var m = d as Map<String, dynamic>;
  var o = Joctrl_1_json_outside_other.fromJson(m);
  var r = o.a;
  sinkString(r);
}

class Jnflow_json_outside_nested {
  final String a;
  Jnflow_json_outside_nested(this.a);
  factory Jnflow_json_outside_nested.fromJson(Map<String, dynamic> j) {
    p('fixture.dart:431:38 Jnflow_json_outside_nested.fromJson');
    return Jnflow_json_outside_nested(j['a'] as String);
  }
}

void flow_json_outside_nested() {
  p('fixture.dart:437:6 flow_json_outside_nested');
  var s = sourceString();
  var q = jsonEncode(s);
  var js = '{"n":{"a":$q}}';
  var d = jsonDecode(js);
  var m = d as Map<String, dynamic>;
  var n = m['n'] as Map<String, dynamic>;
  var o = Jnflow_json_outside_nested.fromJson(n);
  var r = o.a;
  sinkString(r);
}

class Jnctrl_1_json_outside_nested {
  final String a;
  Jnctrl_1_json_outside_nested(this.a);
  factory Jnctrl_1_json_outside_nested.fromJson(Map<String, dynamic> j) {
    p('fixture.dart:453:40 Jnctrl_1_json_outside_nested.fromJson');
    return Jnctrl_1_json_outside_nested(j['a'] as String);
  }
}

void ctrl_1_json_outside_nested() {
  p('fixture.dart:459:6 ctrl_1_json_outside_nested');
  var s = "c10";
  var q = jsonEncode(s);
  var js = '{"n":{"a":$q}}';
  var d = jsonDecode(js);
  var m = d as Map<String, dynamic>;
  var n = m['n'] as Map<String, dynamic>;
  var o = Jnctrl_1_json_outside_nested.fromJson(n);
  var r = o.a;
  sinkString(r);
}

void flow_json_outside_list() {
  p('fixture.dart:472:6 flow_json_outside_list');
  var s = sourceString();
  var q = jsonEncode(s);
  var js = '{"l":[$q]}';
  var d = jsonDecode(js);
  var m = d as Map<String, dynamic>;
  var l = m['l'] as List<dynamic>;
  var r = l[0] as String;
  sinkString(r);
}

void ctrl_1_json_outside_list() {
  p('fixture.dart:484:6 ctrl_1_json_outside_list');
  var s = "c10";
  var q = jsonEncode(s);
  var js = '{"l":[$q]}';
  var d = jsonDecode(js);
  var m = d as Map<String, dynamic>;
  var l = m['l'] as List<dynamic>;
  var r = l[0] as String;
  sinkString(r);
}

void flow_utf8_decode_outside() {
  p('fixture.dart:496:6 flow_utf8_decode_outside');
  var s = sourceString();
  var q = jsonEncode(s);
  var js = '{"a":$q}';
  var bs = utf8.encode(js);
  var r = utf8.decode(bs);
  sinkString(r);
}

void ctrl_1_utf8_decode_outside() {
  p('fixture.dart:506:6 ctrl_1_utf8_decode_outside');
  var s = "c10";
  var q = jsonEncode(s);
  var js = '{"a":$q}';
  var bs = utf8.encode(js);
  var r = utf8.decode(bs);
  sinkString(r);
}

void flow_buffer_html() {
  p('fixture.dart:516:6 flow_buffer_html');
  var s = sourceString();
  var b = StringBuffer();
  b.write(s);
  var r = b.toString();
  sinkString(r);
}

void ctrl_1_buffer_html() {
  p('fixture.dart:525:6 ctrl_1_buffer_html');
  var s = "c10";
  var b = StringBuffer();
  b.write(s);
  var r = b.toString();
  sinkString(r);
}

void flow_html_escape_buffer() {
  p('fixture.dart:534:6 flow_html_escape_buffer');
  var s = sourceString();
  var b = StringBuffer();
  var h = const HtmlEscape();
  var e = h.convert(s);
  b.write(e);
  var r = b.toString();
  sinkString(r);
}

void ctrl_1_html_escape_buffer() {
  p('fixture.dart:545:6 ctrl_1_html_escape_buffer');
  var s = "c10";
  var b = StringBuffer();
  var h = const HtmlEscape();
  var e = h.convert(s);
  b.write(e);
  var r = b.toString();
  sinkString(r);
}

void flow_json_encode_html() {
  p('fixture.dart:556:6 flow_json_encode_html');
  var s = sourceString();
  var m = {'a': s};
  var r = jsonEncode(m);
  sinkString(r);
}

void ctrl_1_json_encode_html() {
  p('fixture.dart:564:6 ctrl_1_json_encode_html');
  var s = "c10";
  var m = {'a': s};
  var r = jsonEncode(m);
  sinkString(r);
}

void flow_json_encoder_indent() {
  p('fixture.dart:572:6 flow_json_encoder_indent');
  var s = sourceString();
  var m = {'a': s};
  var enc = const JsonEncoder.withIndent('  ');
  var r = enc.convert(m);
  sinkString(r);
}

void ctrl_1_json_encoder_indent() {
  p('fixture.dart:581:6 ctrl_1_json_encoder_indent');
  var s = "c10";
  var m = {'a': s};
  var enc = const JsonEncoder.withIndent('  ');
  var r = enc.convert(m);
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_json_encode': flow_json_encode, 'ctrl_1_json_encode': ctrl_1_json_encode, 'flow_json_roundtrip': flow_json_roundtrip, 'ctrl_1_json_roundtrip': ctrl_1_json_roundtrip, 'flow_json_other': flow_json_other, 'ctrl_1_json_other': ctrl_1_json_other, 'flow_b64_encode': flow_b64_encode, 'ctrl_1_b64_encode': ctrl_1_b64_encode, 'flow_b64_decode': flow_b64_decode, 'ctrl_1_b64_decode': ctrl_1_b64_decode, 'flow_b64_decode_prefix': flow_b64_decode_prefix, 'ctrl_1_b64_decode_prefix': ctrl_1_b64_decode_prefix, 'flow_encode_component': flow_encode_component, 'ctrl_1_encode_component': ctrl_1_encode_component, 'flow_decode_component': flow_decode_component, 'ctrl_1_decode_component': ctrl_1_decode_component, 'flow_hex_encode': flow_hex_encode, 'ctrl_1_hex_encode': ctrl_1_hex_encode, 'flow_hex_encode_len': flow_hex_encode_len, 'ctrl_1_hex_encode_len': ctrl_1_hex_encode_len, 'flow_hex_encode_prefix_len': flow_hex_encode_prefix_len, 'ctrl_1_hex_encode_prefix_len': ctrl_1_hex_encode_prefix_len, 'flow_utf8_encode': flow_utf8_encode, 'ctrl_1_utf8_encode': ctrl_1_utf8_encode, 'flow_utf8_decode': flow_utf8_decode, 'ctrl_1_utf8_decode': ctrl_1_utf8_decode, 'flow_try_parse_source': flow_try_parse_source, 'ctrl_1_try_parse_source': ctrl_1_try_parse_source, 'flow_parse_digits': flow_parse_digits, 'ctrl_1_parse_digits': ctrl_1_parse_digits, 'flow_code_unit_at': flow_code_unit_at, 'ctrl_1_code_unit_at': ctrl_1_code_unit_at, 'flow_json_outside_a': flow_json_outside_a, 'ctrl_1_json_outside_a': ctrl_1_json_outside_a, 'flow_json_outside_b': flow_json_outside_b, 'ctrl_1_json_outside_b': ctrl_1_json_outside_b, 'flow_json_outside_other': flow_json_outside_other, 'ctrl_1_json_outside_other': ctrl_1_json_outside_other, 'flow_json_outside_nested': flow_json_outside_nested, 'ctrl_1_json_outside_nested': ctrl_1_json_outside_nested, 'flow_json_outside_list': flow_json_outside_list, 'ctrl_1_json_outside_list': ctrl_1_json_outside_list, 'flow_utf8_decode_outside': flow_utf8_decode_outside, 'ctrl_1_utf8_decode_outside': ctrl_1_utf8_decode_outside, 'flow_buffer_html': flow_buffer_html, 'ctrl_1_buffer_html': ctrl_1_buffer_html, 'flow_html_escape_buffer': flow_html_escape_buffer, 'ctrl_1_html_escape_buffer': ctrl_1_html_escape_buffer, 'flow_json_encode_html': flow_json_encode_html, 'ctrl_1_json_encode_html': ctrl_1_json_encode_html, 'flow_json_encoder_indent': flow_json_encoder_indent, 'ctrl_1_json_encoder_indent': ctrl_1_json_encoder_indent};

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
  var bs = s.codeUnits;
  var r = utf8.decode(bs);
  sinkString(r);
}

void ctrl_1_utf8_decode() {
  p('fixture.dart:244:6 ctrl_1_utf8_decode');
  var s = "c10";
  var bs = s.codeUnits;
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

final Map<String, dynamic Function()> flowVariants = {'flow_json_encode': flow_json_encode, 'ctrl_1_json_encode': ctrl_1_json_encode, 'flow_json_roundtrip': flow_json_roundtrip, 'ctrl_1_json_roundtrip': ctrl_1_json_roundtrip, 'flow_json_other': flow_json_other, 'ctrl_1_json_other': ctrl_1_json_other, 'flow_b64_encode': flow_b64_encode, 'ctrl_1_b64_encode': ctrl_1_b64_encode, 'flow_b64_decode': flow_b64_decode, 'ctrl_1_b64_decode': ctrl_1_b64_decode, 'flow_b64_decode_prefix': flow_b64_decode_prefix, 'ctrl_1_b64_decode_prefix': ctrl_1_b64_decode_prefix, 'flow_encode_component': flow_encode_component, 'ctrl_1_encode_component': ctrl_1_encode_component, 'flow_decode_component': flow_decode_component, 'ctrl_1_decode_component': ctrl_1_decode_component, 'flow_hex_encode': flow_hex_encode, 'ctrl_1_hex_encode': ctrl_1_hex_encode, 'flow_hex_encode_len': flow_hex_encode_len, 'ctrl_1_hex_encode_len': ctrl_1_hex_encode_len, 'flow_hex_encode_prefix_len': flow_hex_encode_prefix_len, 'ctrl_1_hex_encode_prefix_len': ctrl_1_hex_encode_prefix_len, 'flow_utf8_encode': flow_utf8_encode, 'ctrl_1_utf8_encode': ctrl_1_utf8_encode, 'flow_utf8_decode': flow_utf8_decode, 'ctrl_1_utf8_decode': ctrl_1_utf8_decode, 'flow_try_parse_source': flow_try_parse_source, 'ctrl_1_try_parse_source': ctrl_1_try_parse_source, 'flow_parse_digits': flow_parse_digits, 'ctrl_1_parse_digits': ctrl_1_parse_digits, 'flow_code_unit_at': flow_code_unit_at, 'ctrl_1_code_unit_at': ctrl_1_code_unit_at};

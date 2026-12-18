import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_interp_v() {
  p('fixture.dart:11:6 flow_interp_v');
  var s = sourceString();
  var r = '$s';
  sinkString(r);
}

void ctrl_1_interp_v() {
  p('fixture.dart:18:6 ctrl_1_interp_v');
  var s = "c10";
  var r = '$s';
  sinkString(r);
}

void flow_interp_braces() {
  p('fixture.dart:25:6 flow_interp_braces');
  var s = sourceString();
  var r = 'k${s}';
  sinkString(r);
}

void ctrl_1_interp_braces() {
  p('fixture.dart:32:6 ctrl_1_interp_braces');
  var s = "c10";
  var r = 'k${s}';
  sinkString(r);
}

void flow_interp_prefix() {
  p('fixture.dart:39:6 flow_interp_prefix');
  var s = sourceString();
  var r = '${s}'.substring(0, s.length ~/ 2);
  sinkString(r);
}

void ctrl_1_interp_prefix() {
  p('fixture.dart:46:6 ctrl_1_interp_prefix');
  var s = "c10";
  var r = '${s}'.substring(0, s.length ~/ 2);
  sinkString(r);
}

void flow_interp_length() {
  p('fixture.dart:53:6 flow_interp_length');
  var s = sourceString();
  var n = int.parse('${s.length}');
  sink(n);
}

void ctrl_1_interp_length() {
  p('fixture.dart:60:6 ctrl_1_interp_length');
  var s = "c10";
  var n = int.parse('${s.length}');
  sink(n);
}

void flow_interp_type() {
  p('fixture.dart:67:6 flow_interp_type');
  var s = sourceString();
  var n = '${s.runtimeType}'.length;
  sink(n);
}

void ctrl_1_interp_type() {
  p('fixture.dart:74:6 ctrl_1_interp_type');
  var s = "c10";
  var n = '${s.runtimeType}'.length;
  sink(n);
}

void flow_buffer_write() {
  p('fixture.dart:81:6 flow_buffer_write');
  var s = sourceString();
  var b = StringBuffer();
  b.write(s);
  var r = b.toString();
  sinkString(r);
}

void ctrl_1_buffer_write() {
  p('fixture.dart:90:6 ctrl_1_buffer_write');
  var s = "c10";
  var b = StringBuffer();
  b.write(s);
  var r = b.toString();
  sinkString(r);
}

void flow_buffer_other() {
  p('fixture.dart:99:6 flow_buffer_other');
  var s = sourceString();
  var b = StringBuffer();
  var c = StringBuffer();
  b.write(s);
  var r = c.toString();
  sinkString(r);
}

void ctrl_1_buffer_other() {
  p('fixture.dart:109:6 ctrl_1_buffer_other');
  var s = "c10";
  var b = StringBuffer();
  var c = StringBuffer();
  b.write(s);
  var r = c.toString();
  sinkString(r);
}

void flow_to_string() {
  p('fixture.dart:119:6 flow_to_string');
  var s = sourceString();
  var r = s.toString();
  sinkString(r);
}

void ctrl_1_to_string() {
  p('fixture.dart:126:6 ctrl_1_to_string');
  var s = "c10";
  var r = s.toString();
  sinkString(r);
}

void flow_int_to_string() {
  p('fixture.dart:133:6 flow_int_to_string');
  var n = source();
  var r = n.toString();
  sinkString(r);
}

void ctrl_1_int_to_string() {
  p('fixture.dart:140:6 ctrl_1_int_to_string');
  var n = 10;
  var r = n.toString();
  sinkString(r);
}

void flow_to_string_as_fixed() {
  p('fixture.dart:147:6 flow_to_string_as_fixed');
  var n = source();
  var r = n.toStringAsFixed(1);
  sinkString(r);
}

void ctrl_1_to_string_as_fixed() {
  p('fixture.dart:154:6 ctrl_1_to_string_as_fixed');
  var n = 10;
  var r = n.toStringAsFixed(1);
  sinkString(r);
}

void putBuffered(StringBuffer b, String v) {
  p('fixture.dart:161:6 putBuffered');
  b.write(v);
}

void flow_buffer_arg() {
  p('fixture.dart:166:6 flow_buffer_arg');
  var s = sourceString();
  var b = StringBuffer();
  putBuffered(b, s);
  var r = b.toString();
  sinkString(r);
}

void ctrl_1_buffer_arg() {
  p('fixture.dart:175:6 ctrl_1_buffer_arg');
  var s = "c10";
  var b = StringBuffer();
  putBuffered(b, s);
  var r = b.toString();
  sinkString(r);
}

void flow_buffer_writeln() {
  p('fixture.dart:184:6 flow_buffer_writeln');
  var s = sourceString();
  var b = StringBuffer();
  b.writeln(s);
  var r = b.toString();
  sinkString(r);
}

void ctrl_1_buffer_writeln() {
  p('fixture.dart:193:6 ctrl_1_buffer_writeln');
  var s = "c10";
  var b = StringBuffer();
  b.writeln(s);
  var r = b.toString();
  sinkString(r);
}

void flow_buffer_write_all() {
  p('fixture.dart:202:6 flow_buffer_write_all');
  var s = sourceString();
  var b = StringBuffer();
  b.writeAll([s, 'k'], ',');
  var r = b.toString();
  sinkString(r);
}

void ctrl_1_buffer_write_all() {
  p('fixture.dart:211:6 ctrl_1_buffer_write_all');
  var s = "c10";
  var b = StringBuffer();
  b.writeAll([s, 'k'], ',');
  var r = b.toString();
  sinkString(r);
}

void flow_buffer_write_all_other() {
  p('fixture.dart:220:6 flow_buffer_write_all_other');
  var s = sourceString();
  var b = StringBuffer();
  var c = StringBuffer();
  c.writeAll([s, 'k'], ',');
  b.writeAll(['j', 'k'], ',');
  var r = b.toString();
  sinkString(r);
}

void ctrl_1_buffer_write_all_other() {
  p('fixture.dart:231:6 ctrl_1_buffer_write_all_other');
  var s = "c10";
  var b = StringBuffer();
  var c = StringBuffer();
  c.writeAll([s, 'k'], ',');
  b.writeAll(['j', 'k'], ',');
  var r = b.toString();
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_interp_v': flow_interp_v, 'ctrl_1_interp_v': ctrl_1_interp_v, 'flow_interp_braces': flow_interp_braces, 'ctrl_1_interp_braces': ctrl_1_interp_braces, 'flow_interp_prefix': flow_interp_prefix, 'ctrl_1_interp_prefix': ctrl_1_interp_prefix, 'flow_interp_length': flow_interp_length, 'ctrl_1_interp_length': ctrl_1_interp_length, 'flow_interp_type': flow_interp_type, 'ctrl_1_interp_type': ctrl_1_interp_type, 'flow_buffer_write': flow_buffer_write, 'ctrl_1_buffer_write': ctrl_1_buffer_write, 'flow_buffer_other': flow_buffer_other, 'ctrl_1_buffer_other': ctrl_1_buffer_other, 'flow_to_string': flow_to_string, 'ctrl_1_to_string': ctrl_1_to_string, 'flow_int_to_string': flow_int_to_string, 'ctrl_1_int_to_string': ctrl_1_int_to_string, 'flow_to_string_as_fixed': flow_to_string_as_fixed, 'ctrl_1_to_string_as_fixed': ctrl_1_to_string_as_fixed, 'flow_buffer_arg': flow_buffer_arg, 'ctrl_1_buffer_arg': ctrl_1_buffer_arg, 'flow_buffer_writeln': flow_buffer_writeln, 'ctrl_1_buffer_writeln': ctrl_1_buffer_writeln, 'flow_buffer_write_all': flow_buffer_write_all, 'ctrl_1_buffer_write_all': ctrl_1_buffer_write_all, 'flow_buffer_write_all_other': flow_buffer_write_all_other, 'ctrl_1_buffer_write_all_other': ctrl_1_buffer_write_all_other};

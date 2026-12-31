import 'package:rivus_bench_rt/rt.dart';

// closure--cap-two: for each type a flow function and two controls, each of which differs from it in one line.

class RecInt {
  final int data;
  final int tenant;
  RecInt(this.data, this.tenant);
}

void flow_int() {
  p('fixture.dart:11:6 flow_int');
  final s = source();
  final k = 20;
  final r = RecInt(s, k);
  final f = () => r.data; // @p 18-24 fixture.dart:16:13 func-lit
  final g = () => r.tenant; // @p 18-26 fixture.dart:17:13 func-lit
  sink(f());
}

void ctrl_int() {
  p('fixture.dart:21:6 ctrl_int');
  final s = source();
  final k = 20;
  final r = RecInt(s, k);
  final f = () => r.data; // @p 18-24 fixture.dart:26:13 func-lit
  final g = () => r.tenant; // @p 18-26 fixture.dart:27:13 func-lit
  sink(g());
}

void ctrl2_int() {
  p('fixture.dart:31:6 ctrl2_int');
  final s = source();
  final k = 20;
  final r = RecInt(k, s);
  final f = () => r.data; // @p 18-24 fixture.dart:36:13 func-lit
  final g = () => r.tenant; // @p 18-26 fixture.dart:37:13 func-lit
  sink(f());
}

class RecString {
  final String data;
  final String tenant;
  RecString(this.data, this.tenant);
}

void flow_string() {
  p('fixture.dart:47:6 flow_string');
  final s = sourceString();
  final k = 'c20';
  final r = RecString(s, k);
  final f = () => r.data; // @p 18-24 fixture.dart:52:13 func-lit
  final g = () => r.tenant; // @p 18-26 fixture.dart:53:13 func-lit
  sinkString(f());
}

void ctrl_string() {
  p('fixture.dart:57:6 ctrl_string');
  final s = sourceString();
  final k = 'c20';
  final r = RecString(s, k);
  final f = () => r.data; // @p 18-24 fixture.dart:62:13 func-lit
  final g = () => r.tenant; // @p 18-26 fixture.dart:63:13 func-lit
  sinkString(g());
}

void ctrl2_string() {
  p('fixture.dart:67:6 ctrl2_string');
  final s = sourceString();
  final k = 'c20';
  final r = RecString(k, s);
  final f = () => r.data; // @p 18-24 fixture.dart:72:13 func-lit
  final g = () => r.tenant; // @p 18-26 fixture.dart:73:13 func-lit
  sinkString(f());
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};

import 'package:rivus_bench_rt/rt.dart';

// shared--first-use: for each type a flow function and its control, which differs from it in one line.

class RegInt {
  int v, w;
  RegInt(this.v, this.w);
}

RegInt? _cacheInt;

RegInt makeInt() {
  p('fixture.dart:12:8 makeInt');
  return RegInt(20, 30);
}

RegInt oneInt() {
  p('fixture.dart:17:8 oneInt');
  return _cacheInt ??= makeInt();
}

void flow_int() {
  p('fixture.dart:22:6 flow_int');
  _cacheInt = null;
  oneInt().v = source();
  sink(oneInt().v);
}

void ctrl_int() {
  p('fixture.dart:29:6 ctrl_int');
  _cacheInt = null;
  oneInt().v = source();
  sink(oneInt().w);
}

class RegString {
  String v, w;
  RegString(this.v, this.w);
}

RegString? _cacheString;

RegString makeString() {
  p('fixture.dart:43:11 makeString');
  return RegString('c20', 'c30');
}

RegString oneString() {
  p('fixture.dart:48:11 oneString');
  return _cacheString ??= makeString();
}

void flow_string() {
  p('fixture.dart:53:6 flow_string');
  _cacheString = null;
  oneString().v = sourceString();
  sinkString(oneString().v);
}

void ctrl_string() {
  p('fixture.dart:60:6 ctrl_string');
  _cacheString = null;
  oneString().v = sourceString();
  sinkString(oneString().w);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};

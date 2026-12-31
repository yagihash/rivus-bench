import 'package:rivus_bench_rt/rt.dart';

// field--dyn-field: for each type a flow function and two controls, each of which differs from it in one line.

int readInt(dynamic a) => a.x as int; // @p 26-36 fixture.dart:5:5 readInt

class CInt {
  final int x;
  final int y;
  CInt(this.x, this.y);
}

void flow_int() {
  p('fixture.dart:13:6 flow_int');
  final s = source();
  final k = 20;
  final u = CInt(s, k);
  final v = CInt(k, k);
  sink(readInt(u));
}

void ctrl_int() {
  p('fixture.dart:22:6 ctrl_int');
  final s = source();
  final k = 20;
  final u = CInt(k, s);
  final v = CInt(k, k);
  sink(readInt(u));
}

void ctrl2_int() {
  p('fixture.dart:31:6 ctrl2_int');
  final s = source();
  final k = 20;
  final u = CInt(s, k);
  final v = CInt(k, k);
  sink(readInt(v));
}

String readString(dynamic a) => a.x as String; // @p 32-45 fixture.dart:40:8 readString

class CString {
  final String x;
  final String y;
  CString(this.x, this.y);
}

void flow_string() {
  p('fixture.dart:48:6 flow_string');
  final s = sourceString();
  final k = 'c20';
  final u = CString(s, k);
  final v = CString(k, k);
  sinkString(readString(u));
}

void ctrl_string() {
  p('fixture.dart:57:6 ctrl_string');
  final s = sourceString();
  final k = 'c20';
  final u = CString(k, s);
  final v = CString(k, k);
  sinkString(readString(u));
}

void ctrl2_string() {
  p('fixture.dart:66:6 ctrl2_string');
  final s = sourceString();
  final k = 'c20';
  final u = CString(s, k);
  final v = CString(k, k);
  sinkString(readString(v));
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};

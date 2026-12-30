import 'package:rivus_bench_rt/rt.dart';

// origin--hold-buf: for each type a flow function and two controls, each of which differs from it in one line.

class CInt {
  StringBuffer b;
  CInt(this.b);
}

CInt mkInt(StringBuffer b) {
  p('fixture.dart:10:6 mkInt');
  return CInt(b);
}

void flow_int() {
  p('fixture.dart:15:6 flow_int');
  final b = StringBuffer();
  final b2 = StringBuffer(30);
  final s = source();
  final k = 20;
  final c = mkInt(b);
  c.b.write(s);
  final got = b.toString();
  sink(int.parse(got));
}

void ctrl_int() {
  p('fixture.dart:27:6 ctrl_int');
  final b = StringBuffer();
  final b2 = StringBuffer(30);
  final s = source();
  final k = 20;
  final c = mkInt(b);
  c.b.write(s);
  final got = b2.toString();
  sink(int.parse(got));
}

void ctrl2_int() {
  p('fixture.dart:39:6 ctrl2_int');
  final b = StringBuffer();
  final b2 = StringBuffer(30);
  final s = source();
  final k = 20;
  final c = mkInt(b);
  c.b.write(k);
  final got = b.toString();
  sink(int.parse(got));
}

class CString {
  StringBuffer b;
  CString(this.b);
}

CString mkString(StringBuffer b) {
  p('fixture.dart:56:9 mkString');
  return CString(b);
}

void flow_string() {
  p('fixture.dart:61:6 flow_string');
  final b = StringBuffer();
  final b2 = StringBuffer('c30');
  final s = sourceString();
  final k = 'c20';
  final c = mkString(b);
  c.b.write(s);
  final got = b.toString();
  sinkString(got);
}

void ctrl_string() {
  p('fixture.dart:73:6 ctrl_string');
  final b = StringBuffer();
  final b2 = StringBuffer('c30');
  final s = sourceString();
  final k = 'c20';
  final c = mkString(b);
  c.b.write(s);
  final got = b2.toString();
  sinkString(got);
}

void ctrl2_string() {
  p('fixture.dart:85:6 ctrl2_string');
  final b = StringBuffer();
  final b2 = StringBuffer('c30');
  final s = sourceString();
  final k = 'c20';
  final c = mkString(b);
  c.b.write(k);
  final got = b.toString();
  sinkString(got);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};

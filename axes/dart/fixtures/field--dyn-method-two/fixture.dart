import 'package:rivus_bench_rt/rt.dart';

// field--dyn-method-two: for each type a flow function and two controls, each of which differs from it in one line.

int readInt(dynamic a) => (a.pick() as ItInt).v; // @p 26-47 fixture.dart:5:5 readInt

class ItInt {
  final int v;
  final int w;
  ItInt(this.v, this.w);
}

class AInt {
  final int x;
  final int y;
  AInt(this.x, this.y);
  ItInt pick() => ItInt(x, y); // @p 18-29 fixture.dart:17:9 AInt.pick
}

class BInt {
  final int x;
  final int y;
  BInt(this.x, this.y);
  ItInt pick() => ItInt(y, x); // @p 18-29 fixture.dart:24:9 BInt.pick
}

void flow_int() {
  p('fixture.dart:27:6 flow_int');
  final s = source();
  final k = 20;
  final u = AInt(s, k);
  final z = BInt(s, k);
  sink(readInt(u));
}

void ctrl_int() {
  p('fixture.dart:36:6 ctrl_int');
  final s = source();
  final k = 20;
  final u = AInt(k, s);
  final z = BInt(s, k);
  sink(readInt(u));
}

void ctrl2_int() {
  p('fixture.dart:45:6 ctrl2_int');
  final s = source();
  final k = 20;
  final u = AInt(s, k);
  final z = BInt(s, k);
  sink(readInt(z));
}

String readString(dynamic a) => (a.pick() as ItString).v; // @p 32-56 fixture.dart:54:8 readString

class ItString {
  final String v;
  final String w;
  ItString(this.v, this.w);
}

class AString {
  final String x;
  final String y;
  AString(this.x, this.y);
  ItString pick() => ItString(x, y); // @p 21-35 fixture.dart:66:12 AString.pick
}

class BString {
  final String x;
  final String y;
  BString(this.x, this.y);
  ItString pick() => ItString(y, x); // @p 21-35 fixture.dart:73:12 BString.pick
}

void flow_string() {
  p('fixture.dart:76:6 flow_string');
  final s = sourceString();
  final k = 'c20';
  final u = AString(s, k);
  final z = BString(s, k);
  sinkString(readString(u));
}

void ctrl_string() {
  p('fixture.dart:85:6 ctrl_string');
  final s = sourceString();
  final k = 'c20';
  final u = AString(k, s);
  final z = BString(s, k);
  sinkString(readString(u));
}

void ctrl2_string() {
  p('fixture.dart:94:6 ctrl2_string');
  final s = sourceString();
  final k = 'c20';
  final u = AString(s, k);
  final z = BString(s, k);
  sinkString(readString(z));
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'ctrl2_int': ctrl2_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string, 'ctrl2_string': ctrl2_string};

import 'package:rivus_bench_rt/rt.dart';

// combo--alias-key-ref: for each type a flow function and its control, which differs from it in one line.

class ObjInt {
  int f = 30;
}

void flow_int() {
  p('fixture.dart:9:6 flow_int');
  final m = {'j': ObjInt(), 'k': ObjInt()};
  final r = m['j']!;
  r.f = source();
  sink(m['j']!.f);
}

void ctrl_int() {
  p('fixture.dart:17:6 ctrl_int');
  final m = {'j': ObjInt(), 'k': ObjInt()};
  final r = m['j']!;
  r.f = source();
  sink(m['k']!.f);
}

class ObjString {
  String f = 'c30';
}

void flow_string() {
  p('fixture.dart:29:6 flow_string');
  final m = {'j': ObjString(), 'k': ObjString()};
  final r = m['j']!;
  r.f = sourceString();
  sinkString(m['j']!.f);
}

void ctrl_string() {
  p('fixture.dart:37:6 ctrl_string');
  final m = {'j': ObjString(), 'k': ObjString()};
  final r = m['j']!;
  r.f = sourceString();
  sinkString(m['k']!.f);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};

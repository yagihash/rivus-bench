import 'package:rivus_bench_rt/rt.dart';

// combo--alias-key-iter: for each type a flow function and its control, which differs from it in one line.

class ObjInt {
  int f = 30;
}

void flow_int() {
  p('fixture.dart:9:6 flow_int');
  final s = source();
  final c = 20;
  final m = {'j': ObjInt(), 'k': ObjInt()};
  for (final e in m.entries) {
    e.value.f = s;
  }
  sink(m['k']!.f);
}

void ctrl_int() {
  p('fixture.dart:20:6 ctrl_int');
  final s = source();
  final c = 20;
  final m = {'j': ObjInt(), 'k': ObjInt()};
  for (final e in m.entries) {
    e.value.f = c;
  }
  sink(m['k']!.f);
}

class ObjString {
  String f = 'c30';
}

void flow_string() {
  p('fixture.dart:35:6 flow_string');
  final s = sourceString();
  final c = 'c20';
  final m = {'j': ObjString(), 'k': ObjString()};
  for (final e in m.entries) {
    e.value.f = s;
  }
  sinkString(m['k']!.f);
}

void ctrl_string() {
  p('fixture.dart:46:6 ctrl_string');
  final s = sourceString();
  final c = 'c20';
  final m = {'j': ObjString(), 'k': ObjString()};
  for (final e in m.entries) {
    e.value.f = c;
  }
  sinkString(m['k']!.f);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};

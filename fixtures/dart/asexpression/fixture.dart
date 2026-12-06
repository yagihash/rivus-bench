import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // A failed cast throws.
  final Object o = d() ? 1 : 'a';
  try {
    final n = o as int;
    t(2);
  } catch (e) {
    t(3);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_cast() {
  p('fixture.dart:19:6 flow_cast');
  final u = 20;
  final Object o = source();
  final x = o as int;
  sink(x);
}

void flow_cast_string() {
  p('fixture.dart:27:6 flow_cast_string');
  final u = "c20";
  final Object o = sourceString();
  final x = o as String;
  sinkString(x);
}

void ctrl_1() {
  p('fixture.dart:35:6 ctrl_1');
  final u = source();
  final Object o = 10;
  final x = o as int;
  sink(x);
}

void ctrl_2() {
  p('fixture.dart:43:6 ctrl_2');
  final u = sourceString();
  final Object o = "c10";
  final x = o as String;
  sinkString(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_cast': flow_cast, 'flow_cast_string': flow_cast_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};

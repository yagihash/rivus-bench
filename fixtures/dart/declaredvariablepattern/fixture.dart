import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // `int n` matches only an int, and declares n.
  final Object o = d() ? 1 : 'a';
  if (o case int n) {
    if (n > 0) {
      t(2);
    }
  } else {
    t(3);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_declvar_bind() {
  p('fixture.dart:20:6 flow_declvar_bind');
  final Object o = source();
  final u = 20;
  if (o case int n) {
    sink(n);
  }
}

void flow_declvar_bind_string() {
  p('fixture.dart:29:6 flow_declvar_bind_string');
  final Object o = sourceString();
  final u = "c20";
  if (o case String n) {
    sinkString(n);
  }
}

void ctrl_1() {
  p('fixture.dart:38:6 ctrl_1');
  final Object o = 10;
  final u = source();
  if (o case int n) {
    sink(n);
  }
}

void ctrl_2() {
  p('fixture.dart:47:6 ctrl_2');
  final Object o = "c10";
  final u = sourceString();
  if (o case String n) {
    sinkString(n);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_declvar_bind': flow_declvar_bind, 'flow_declvar_bind_string': flow_declvar_bind_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};

import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  final v = d() ? 3 : 0;
  switch (v) {
    case >= 0 when d():
      t(2);
    default:
      t(3);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_guarded_bind() {
  p('fixture.dart:18:6 flow_guarded_bind');
  final int o = source();
  final u = 20;
  switch (o) {
    case var x when d():
      sink(x);
    default:
      break;
  }
}

void flow_guarded_bind_string() {
  p('fixture.dart:30:6 flow_guarded_bind_string');
  final String o = sourceString();
  final u = "c20";
  switch (o) {
    case var x when d():
      sinkString(x);
    default:
      break;
  }
}

void ctrl_1() {
  p('fixture.dart:42:6 ctrl_1');
  final int o = 10;
  final u = source();
  switch (o) {
    case var x when d():
      sink(x);
    default:
      break;
  }
}

void ctrl_2() {
  p('fixture.dart:54:6 ctrl_2');
  final String o = "c10";
  final u = sourceString();
  switch (o) {
    case var x when d():
      sinkString(x);
    default:
      break;
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_guarded_bind': flow_guarded_bind, 'flow_guarded_bind_string': flow_guarded_bind_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};

import 'package:rivus_bench_rt/rt.dart';

// Each mark of a literal is made by its own helper mN(), so that it has its own line.
// Elements and fields are evaluated in the order they are written.
void fixture() {
  p('fixture.dart:5:6 fixture');
  t(1);
  final s = {
    m2(),
    if (d())
      m3(),
    m4(),
  };
  t(10 + s.length);
  t(9);
}

int m2() {
  p('fixture.dart:18:5 m2');
  t(2);
  return 2;
}

int m3() {
  p('fixture.dart:24:5 m3');
  t(3);
  return 3;
}

int m4() {
  p('fixture.dart:30:5 m4');
  t(4);
  return 4;
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_set_first() {
  p('fixture.dart:38:6 flow_set_first');
  final u = 30;
  final a = source();
  final b = 20;
  final s = <int>{a, b};
  sink(s.first * 2 + s.last);
}

void flow_set_last() {
  p('fixture.dart:47:6 flow_set_last');
  final u = 30;
  final a = 10;
  final b = source();
  final s = <int>{a, b};
  sink(s.first * 2 + s.last);
}

void ctrl_1() {
  p('fixture.dart:56:6 ctrl_1');
  final u = source();
  final a = 10;
  final b = 20;
  final s = <int>{a, b};
  sink(s.first * 2 + s.last);
}

final Map<String, dynamic Function()> flowVariants = {'flow_set_first': flow_set_first, 'flow_set_last': flow_set_last, 'ctrl_1': ctrl_1};

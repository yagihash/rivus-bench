import 'package:rivus_bench_rt/rt.dart';

// An object pattern reads each field through its getter: a call the source does not write.
class A {
  int get x {
    p('fixture.dart:5:11 A.x');
    t(2);
    return 1;
  }

  int get y => 2; // @p 15-16 fixture.dart:11:11 A.y
}

void fixture() {
  p('fixture.dart:14:6 fixture');
  t(1);
  // The type test comes first; then the getters are called, in the order the fields are written.
  final Object o = d() ? A() : 'a';
  if (o case A(x: var v, :var y)) {
    t(3);
  } else {
    t(4);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Pair {
  final int first;
  final int second;
  const Pair(this.first, this.second);
}

void flow_patfield_second() {
  p('fixture.dart:35:6 flow_patfield_second');
  final a = 10;
  final b = source();
  final pr = Pair(a, b);
  final u = 30;
  if (pr case Pair(second: var v)) {
    sink(v);
  }
}

void ctrl_1() {
  p('fixture.dart:46:6 ctrl_1');
  final a = 10;
  final b = 20;
  final pr = Pair(a, b);
  final u = source();
  if (pr case Pair(second: var v)) {
    sink(v);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_patfield_second': flow_patfield_second, 'ctrl_1': ctrl_1};

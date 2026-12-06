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

class Pairflow_patfield_second {
  final int first;
  final int second;
  const Pairflow_patfield_second(this.first, this.second);
}

void flow_patfield_second() {
  p('fixture.dart:35:6 flow_patfield_second');
  final a = 10;
  final b = source();
  final pr = Pairflow_patfield_second(a, b);
  final u = 30;
  if (pr case Pairflow_patfield_second(second: var v)) {
    sink(v);
  }
}

class Pairflow_patfield_second_string {
  final String first;
  final String second;
  const Pairflow_patfield_second_string(this.first, this.second);
}

void flow_patfield_second_string() {
  p('fixture.dart:52:6 flow_patfield_second_string');
  final a = "c10";
  final b = sourceString();
  final pr = Pairflow_patfield_second_string(a, b);
  final u = "c30";
  if (pr case Pairflow_patfield_second_string(second: var v)) {
    sinkString(v);
  }
}

class Pairctrl_1 {
  final int first;
  final int second;
  const Pairctrl_1(this.first, this.second);
}

void ctrl_1() {
  p('fixture.dart:69:6 ctrl_1');
  final a = 10;
  final b = 20;
  final pr = Pairctrl_1(a, b);
  final u = source();
  if (pr case Pairctrl_1(second: var v)) {
    sink(v);
  }
}

class Pairctrl_2 {
  final String first;
  final String second;
  const Pairctrl_2(this.first, this.second);
}

void ctrl_2() {
  p('fixture.dart:86:6 ctrl_2');
  final a = "c10";
  final b = "c20";
  final pr = Pairctrl_2(a, b);
  final u = sourceString();
  if (pr case Pairctrl_2(second: var v)) {
    sinkString(v);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_patfield_second': flow_patfield_second, 'flow_patfield_second_string': flow_patfield_second_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};

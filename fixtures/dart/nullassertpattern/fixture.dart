import 'package:rivus_bench_rt/rt.dart';

// Refutable patterns in switch and if-case. The value comes from d(), so both the
// matching and the failing path run.
class Num {
  final int v;
  const Num(this.v);

  // A relational pattern calls this operator on the value: an implicit call.
  bool operator <(Num o) {
    p('fixture.dart:10:17 Num.<');
    t(7);
    return v < o.v;
  }

  // A constant pattern compares the constant with the value through this operator.
  @override
  bool operator ==(Object o) {
    p('fixture.dart:18:17 Num.==');
    t(8);
    return o is Num && o.v == v;
  }

  @override
  int get hashCode => v; // @p 22-23 fixture.dart:25:11 Num.hashCode
}

void fixture() {
  p('fixture.dart:28:6 fixture');
  t(1);
  // A null value throws, and nothing catches it: the run ends with a throw.
  final Object? v = d() ? 5 : null;
  if (v case var x!) {
    t(2);
  }
  t(3);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_nullassert_pass() {
  p('fixture.dart:42:6 flow_nullassert_pass');
  final int? o = source();
  final u = 20;
  if (o case var x!) {
    sink(x);
  }
}

void flow_nullassert_pass_string() {
  p('fixture.dart:51:6 flow_nullassert_pass_string');
  final String? o = sourceString();
  final u = "c20";
  if (o case var x!) {
    sinkString(x);
  }
}

void ctrl_1() {
  p('fixture.dart:60:6 ctrl_1');
  final int? o = 10;
  final u = source();
  if (o case var x!) {
    sink(x);
  }
}

void ctrl_2() {
  p('fixture.dart:69:6 ctrl_2');
  final String? o = "c10";
  final u = sourceString();
  if (o case var x!) {
    sinkString(x);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_nullassert_pass': flow_nullassert_pass, 'flow_nullassert_pass_string': flow_nullassert_pass_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};

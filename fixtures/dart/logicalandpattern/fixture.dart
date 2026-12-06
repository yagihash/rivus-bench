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
  final v = d() ? 7 : (d() ? 2 : 12);
  switch (v) {
    case > 1 && < 10 when d():
      t(2);
    case > 1 && < 10:
      t(3);
    default:
      t(4);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_andpat_then() {
  p('fixture.dart:45:6 flow_andpat_then');
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = 40;
  if (o case >= 0 && < 100) {
    r = source();
  }
  sink(r);
}

void flow_andpat_skip() {
  p('fixture.dart:56:6 flow_andpat_skip');
  final int o = d() ? 30 : -1;
  var r = source();
  final u = 40;
  if (o case >= 0 && < 100) {
    r = 20;
  }
  sink(r);
}

void flow_andpat_decide() {
  p('fixture.dart:67:6 flow_andpat_decide');
  final int o = d() ? source() : -1;
  var r = 10;
  final u = 40;
  if (o case >= 0 && < 100) {
    r = 20;
  }
  sink(r);
}

void flow_andpat_then_string() {
  p('fixture.dart:78:6 flow_andpat_then_string');
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = "c40";
  if (o case >= 0 && < 100) {
    r = sourceString();
  }
  sinkString(r);
}

void flow_andpat_skip_string() {
  p('fixture.dart:89:6 flow_andpat_skip_string');
  final int o = d() ? 30 : -1;
  var r = sourceString();
  final u = "c40";
  if (o case >= 0 && < 100) {
    r = "c20";
  }
  sinkString(r);
}

void flow_andpat_decide_string() {
  p('fixture.dart:100:6 flow_andpat_decide_string');
  final int o = d() ? source() : -1;
  var r = "c10";
  final u = "c40";
  if (o case >= 0 && < 100) {
    r = "c20";
  }
  sinkString(r);
}

void ctrl_1() {
  p('fixture.dart:111:6 ctrl_1');
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = source();
  if (o case >= 0 && < 100) {
    r = 20;
  }
  sink(r);
}

void ctrl_2() {
  p('fixture.dart:122:6 ctrl_2');
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = sourceString();
  if (o case >= 0 && < 100) {
    r = "c20";
  }
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_andpat_then': flow_andpat_then, 'flow_andpat_skip': flow_andpat_skip, 'flow_andpat_decide': flow_andpat_decide, 'flow_andpat_then_string': flow_andpat_then_string, 'flow_andpat_skip_string': flow_andpat_skip_string, 'flow_andpat_decide_string': flow_andpat_decide_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};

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
  final v = d() ? 5 : null;
  switch (v) {
    case var x? when d():
      t(2);
    case var x?:
      t(3);
    default:
      t(4);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_nullchk_then() {
  p('fixture.dart:45:6 flow_nullchk_then');
  final int? o = (30 >= 0 && d()) ? source() : null;
  var r = 10;
  final u = 40;
  if (o case var x?) {
    r = x;
  }
  sink(r);
}

void flow_nullchk_skip() {
  p('fixture.dart:56:6 flow_nullchk_skip');
  final int? o = (30 >= 0 && d()) ? 20 : null;
  var r = source();
  final u = 40;
  if (o case var x?) {
    r = x;
  }
  sink(r);
}

void flow_nullchk_decide() {
  p('fixture.dart:67:6 flow_nullchk_decide');
  final int? o = (source() >= 0 && d()) ? 20 : null;
  var r = 10;
  final u = 40;
  if (o case var x?) {
    r = x;
  }
  sink(r);
}

void flow_nullchk_then_string() {
  p('fixture.dart:78:6 flow_nullchk_then_string');
  final String? o = (30 >= 0 && d()) ? sourceString() : null;
  var r = "c10";
  final u = "c40";
  if (o case var x?) {
    r = x;
  }
  sinkString(r);
}

void flow_nullchk_skip_string() {
  p('fixture.dart:89:6 flow_nullchk_skip_string');
  final String? o = (30 >= 0 && d()) ? "c20" : null;
  var r = sourceString();
  final u = "c40";
  if (o case var x?) {
    r = x;
  }
  sinkString(r);
}

void flow_nullchk_decide_string() {
  p('fixture.dart:100:6 flow_nullchk_decide_string');
  final String? o = (source() >= 0 && d()) ? "c20" : null;
  var r = "c10";
  final u = "c40";
  if (o case var x?) {
    r = x;
  }
  sinkString(r);
}

void ctrl_1() {
  p('fixture.dart:111:6 ctrl_1');
  final int? o = (30 >= 0 && d()) ? 20 : null;
  var r = 10;
  final u = source();
  if (o case var x?) {
    r = x;
  }
  sink(r);
}

void ctrl_2() {
  p('fixture.dart:122:6 ctrl_2');
  final String? o = (30 >= 0 && d()) ? "c20" : null;
  var r = "c10";
  final u = sourceString();
  if (o case var x?) {
    r = x;
  }
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_nullchk_then': flow_nullchk_then, 'flow_nullchk_skip': flow_nullchk_skip, 'flow_nullchk_decide': flow_nullchk_decide, 'flow_nullchk_then_string': flow_nullchk_then_string, 'flow_nullchk_skip_string': flow_nullchk_skip_string, 'flow_nullchk_decide_string': flow_nullchk_decide_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};

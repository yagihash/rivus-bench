import 'package:rivus_bench_rt/rt.dart';

int inc(int x) {
  p('fixture.dart:3:5 inc');
  t(2);
  return x + 1;
}

T same<T>(T v) {
  p('fixture.dart:9:3 same');
  t(3);
  return v;
}

typedef IntFn = int Function(int);

int apply(IntFn f, int v) {
  p('fixture.dart:17:5 apply');
  var r = f(v);
  return r;
}

int cmp(int a, int b) {
  p('fixture.dart:23:5 cmp');
  t(4);
  return a - b;
}

void fixture() {
  p('fixture.dart:29:6 fixture');
  t(1);
  // A tear-off passed on, then called by its holder.
  var r = apply(inc, 1);
  // A tear-off kept in a variable, and a generic one instantiated at the reference.
  var g = inc;
  IntFn h = same<int>;
  if (d()) {
    r = g(2);
  } else {
    r = h(3);
  }
  // A tear-off called from the SDK.
  var xs = [2, 1];
  xs.sort(cmp);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

T sameg<T>(T v) {
  p('fixture.dart:50:3 sameg');
  return v;
}

void flow_ref_call() {
  p('fixture.dart:55:6 flow_ref_call');
  final u = 20;
  final a = source();
  final f = sameg<int>;
  final r = f(a);
  sink(r);
}

void flow_ref_call_string() {
  p('fixture.dart:64:6 flow_ref_call_string');
  final u = "c20";
  final a = sourceString();
  final f = sameg<String>;
  final r = f(a);
  sinkString(r);
}

void ctrl_1() {
  p('fixture.dart:73:6 ctrl_1');
  final u = source();
  final a = 10;
  final f = sameg<int>;
  final r = f(a);
  sink(r);
}

void ctrl_2() {
  p('fixture.dart:82:6 ctrl_2');
  final u = sourceString();
  final a = "c10";
  final f = sameg<String>;
  final r = f(a);
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_ref_call': flow_ref_call, 'flow_ref_call_string': flow_ref_call_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};

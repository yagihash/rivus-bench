import 'package:rivus_bench_rt/rt.dart';

void none() {
  p('fixture.dart:3:6 none');
  t(2);
}

// Required, optional positional and named parameters.
int mix(int a, [int b = 2]) {
  p('fixture.dart:9:5 mix');
  t(3);
  return a + b;
}

int named(int a, {int c = 3}) {
  p('fixture.dart:15:5 named');
  t(4);
  return a + c;
}

void fixture() {
  p('fixture.dart:21:6 fixture');
  t(1);
  none();
  var r = mix(1);
  if (d()) {
    r = named(1, c: 7);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int mixflow_list_positional(int x, {int q = 5}) {
  p('fixture.dart:34:5 mixflow_list_positional');
  return x * 2 + q;
}

void flow_list_positional() {
  p('fixture.dart:39:6 flow_list_positional');
  final a = source();
  final b = 20;
  final u = 30;
  final r = mixflow_list_positional(a, q: b);
  sink(r);
}

int mixflow_list_named(int x, {int q = 5}) {
  p('fixture.dart:48:5 mixflow_list_named');
  return x * 2 + q;
}

void flow_list_named() {
  p('fixture.dart:53:6 flow_list_named');
  final a = 10;
  final b = source();
  final u = 30;
  final r = mixflow_list_named(a, q: b);
  sink(r);
}

int mixctrl_1(int x, {int q = 5}) {
  p('fixture.dart:62:5 mixctrl_1');
  return x * 2 + q;
}

void ctrl_1() {
  p('fixture.dart:67:6 ctrl_1');
  final a = 10;
  final b = 20;
  final u = source();
  final r = mixctrl_1(a, q: b);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_list_positional': flow_list_positional, 'flow_list_named': flow_list_named, 'ctrl_1': ctrl_1};

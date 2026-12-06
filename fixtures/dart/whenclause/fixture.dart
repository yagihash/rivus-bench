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

void flow_when_then() {
  p('fixture.dart:18:6 flow_when_then');
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = 40;
  switch (o) {
    case var x when x >= 0:
      r = source();
    default:
      break;
  }
  sink(r);
}

void flow_when_skip() {
  p('fixture.dart:32:6 flow_when_skip');
  final int o = d() ? 30 : -1;
  var r = source();
  final u = 40;
  switch (o) {
    case var x when x >= 0:
      r = 20;
    default:
      break;
  }
  sink(r);
}

void flow_when_guard() {
  p('fixture.dart:46:6 flow_when_guard');
  final int o = d() ? source() : -1;
  var r = 10;
  final u = 40;
  switch (o) {
    case var x when x >= 0:
      r = 20;
    default:
      break;
  }
  sink(r);
}

void flow_when_then_string() {
  p('fixture.dart:60:6 flow_when_then_string');
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = "c40";
  switch (o) {
    case var x when x >= 0:
      r = sourceString();
    default:
      break;
  }
  sinkString(r);
}

void flow_when_skip_string() {
  p('fixture.dart:74:6 flow_when_skip_string');
  final int o = d() ? 30 : -1;
  var r = sourceString();
  final u = "c40";
  switch (o) {
    case var x when x >= 0:
      r = "c20";
    default:
      break;
  }
  sinkString(r);
}

void flow_when_guard_string() {
  p('fixture.dart:88:6 flow_when_guard_string');
  final int o = d() ? source() : -1;
  var r = "c10";
  final u = "c40";
  switch (o) {
    case var x when x >= 0:
      r = "c20";
    default:
      break;
  }
  sinkString(r);
}

void ctrl_1() {
  p('fixture.dart:102:6 ctrl_1');
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = source();
  switch (o) {
    case var x when x >= 0:
      r = 20;
    default:
      break;
  }
  sink(r);
}

void ctrl_2() {
  p('fixture.dart:116:6 ctrl_2');
  final int o = d() ? 30 : -1;
  var r = "c10";
  final u = sourceString();
  switch (o) {
    case var x when x >= 0:
      r = "c20";
    default:
      break;
  }
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_when_then': flow_when_then, 'flow_when_skip': flow_when_skip, 'flow_when_guard': flow_when_guard, 'flow_when_then_string': flow_when_then_string, 'flow_when_skip_string': flow_when_skip_string, 'flow_when_guard_string': flow_when_guard_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};

import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  for (var x in [1, 2]) {
    t(2);
    if (d()) {
      t(3);
      continue;
    }
    t(4);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_continue_after() {
  p('fixture.dart:19:6 flow_continue_after');
  var x = 10;
  final c = 30;
  final u = 40;
  for (var i = 0; i < 2; i++) {
    if (c >= 0 && d()) {
      continue;
    }
    x = source();
  }
  sink(x);
}

void flow_continue_all() {
  p('fixture.dart:33:6 flow_continue_all');
  var x = source();
  final c = 30;
  final u = 40;
  for (var i = 0; i < 2; i++) {
    if (c >= 0 && d()) {
      continue;
    }
    x = 20;
  }
  sink(x);
}

void flow_continue_cond() {
  p('fixture.dart:47:6 flow_continue_cond');
  var x = 10;
  final c = source();
  final u = 40;
  for (var i = 0; i < 2; i++) {
    if (c >= 0 && d()) {
      continue;
    }
    x = 20;
  }
  sink(x);
}

void flow_continue_after_string() {
  p('fixture.dart:61:6 flow_continue_after_string');
  var x = "c10";
  final c = 30;
  final u = "c40";
  for (var i = 0; i < 2; i++) {
    if (c >= 0 && d()) {
      continue;
    }
    x = sourceString();
  }
  sinkString(x);
}

void flow_continue_all_string() {
  p('fixture.dart:75:6 flow_continue_all_string');
  var x = sourceString();
  final c = 30;
  final u = "c40";
  for (var i = 0; i < 2; i++) {
    if (c >= 0 && d()) {
      continue;
    }
    x = "c20";
  }
  sinkString(x);
}

void flow_continue_cond_string() {
  p('fixture.dart:89:6 flow_continue_cond_string');
  var x = "c10";
  final c = source();
  final u = "c40";
  for (var i = 0; i < 2; i++) {
    if (c >= 0 && d()) {
      continue;
    }
    x = "c20";
  }
  sinkString(x);
}

void ctrl_1() {
  p('fixture.dart:103:6 ctrl_1');
  var x = 10;
  final c = 30;
  final u = source();
  for (var i = 0; i < 2; i++) {
    if (c >= 0 && d()) {
      continue;
    }
    x = 20;
  }
  sink(x);
}

void ctrl_2() {
  p('fixture.dart:117:6 ctrl_2');
  var x = "c10";
  final c = 30;
  final u = sourceString();
  for (var i = 0; i < 2; i++) {
    if (c >= 0 && d()) {
      continue;
    }
    x = "c20";
  }
  sinkString(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_continue_after': flow_continue_after, 'flow_continue_all': flow_continue_all, 'flow_continue_cond': flow_continue_cond, 'flow_continue_after_string': flow_continue_after_string, 'flow_continue_all_string': flow_continue_all_string, 'flow_continue_cond_string': flow_continue_cond_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};

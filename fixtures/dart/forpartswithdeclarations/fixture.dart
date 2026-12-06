import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // Two variables and two updates; the loop ends when they meet or d() is false.
  for (var i = 0, j = 4; i < j - 2 && d(); i++, j--) {
    t(2);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_forparts_first() {
  p('fixture.dart:15:6 flow_forparts_first');
  var x = 30;
  final c = 40;
  final u = 50;
  for (var i = source(), j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

void flow_forparts_second() {
  p('fixture.dart:27:6 flow_forparts_second');
  var x = 30;
  final c = 40;
  final u = 50;
  for (var i = 10, j = source(); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

void flow_forparts_skip() {
  p('fixture.dart:39:6 flow_forparts_skip');
  var x = source();
  final c = 40;
  final u = 50;
  for (var i = 10, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

void flow_forparts_cond() {
  p('fixture.dart:51:6 flow_forparts_cond');
  var x = 30;
  final c = source();
  final u = 50;
  for (var i = 10, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

void flow_forparts_first_string() {
  p('fixture.dart:63:6 flow_forparts_first_string');
  var x = "c30";
  final c = 40;
  final u = "c50";
  for (var i = sourceString(), j = "c20"; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sinkString(x);
}

void flow_forparts_second_string() {
  p('fixture.dart:75:6 flow_forparts_second_string');
  var x = "c30";
  final c = 40;
  final u = "c50";
  for (var i = "c10", j = sourceString(); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sinkString(x);
}

void flow_forparts_skip_string() {
  p('fixture.dart:87:6 flow_forparts_skip_string');
  var x = sourceString();
  final c = 40;
  final u = "c50";
  for (var i = "c10", j = "c20"; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sinkString(x);
}

void flow_forparts_cond_string() {
  p('fixture.dart:99:6 flow_forparts_cond_string');
  var x = "c30";
  final c = source();
  final u = "c50";
  for (var i = "c10", j = "c20"; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sinkString(x);
}

void ctrl_1() {
  p('fixture.dart:111:6 ctrl_1');
  var x = 30;
  final c = 40;
  final u = source();
  for (var i = 10, j = 20; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

void ctrl_2() {
  p('fixture.dart:123:6 ctrl_2');
  var x = "c30";
  final c = 40;
  final u = sourceString();
  for (var i = "c10", j = "c20"; c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sinkString(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_forparts_first': flow_forparts_first, 'flow_forparts_second': flow_forparts_second, 'flow_forparts_skip': flow_forparts_skip, 'flow_forparts_cond': flow_forparts_cond, 'flow_forparts_first_string': flow_forparts_first_string, 'flow_forparts_second_string': flow_forparts_second_string, 'flow_forparts_skip_string': flow_forparts_skip_string, 'flow_forparts_cond_string': flow_forparts_cond_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};

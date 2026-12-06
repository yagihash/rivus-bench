import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  var n = 0;
  while (n < 2 && d()) {
    t(2);
    n++;
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_while_body() {
  p('fixture.dart:16:6 flow_while_body');
  var x = 10;
  final c = 30;
  final u = 40;
  var n = 0;
  while (n < 2 && c >= 0 && d()) {
    x = source();
    n++;
  }
  sink(x);
}

void flow_while_skip() {
  p('fixture.dart:29:6 flow_while_skip');
  var x = source();
  final c = 30;
  final u = 40;
  var n = 0;
  while (n < 2 && c >= 0 && d()) {
    x = 20;
    n++;
  }
  sink(x);
}

void flow_while_cond() {
  p('fixture.dart:42:6 flow_while_cond');
  var x = 10;
  final c = source();
  final u = 40;
  var n = 0;
  while (n < 2 && c >= 0 && d()) {
    x = 20;
    n++;
  }
  sink(x);
}

void flow_while_body_string() {
  p('fixture.dart:55:6 flow_while_body_string');
  var x = "c10";
  final c = 30;
  final u = "c40";
  var n = 0;
  while (n < 2 && c >= 0 && d()) {
    x = sourceString();
    n++;
  }
  sinkString(x);
}

void flow_while_skip_string() {
  p('fixture.dart:68:6 flow_while_skip_string');
  var x = sourceString();
  final c = 30;
  final u = "c40";
  var n = 0;
  while (n < 2 && c >= 0 && d()) {
    x = "c20";
    n++;
  }
  sinkString(x);
}

void flow_while_cond_string() {
  p('fixture.dart:81:6 flow_while_cond_string');
  var x = "c10";
  final c = source();
  final u = "c40";
  var n = 0;
  while (n < 2 && c >= 0 && d()) {
    x = "c20";
    n++;
  }
  sinkString(x);
}

void ctrl_1() {
  p('fixture.dart:94:6 ctrl_1');
  var x = 10;
  final c = 30;
  final u = source();
  var n = 0;
  while (n < 2 && c >= 0 && d()) {
    x = 20;
    n++;
  }
  sink(x);
}

void ctrl_2() {
  p('fixture.dart:107:6 ctrl_2');
  var x = "c10";
  final c = 30;
  final u = sourceString();
  var n = 0;
  while (n < 2 && c >= 0 && d()) {
    x = "c20";
    n++;
  }
  sinkString(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_while_body': flow_while_body, 'flow_while_skip': flow_while_skip, 'flow_while_cond': flow_while_cond, 'flow_while_body_string': flow_while_body_string, 'flow_while_skip_string': flow_while_skip_string, 'flow_while_cond_string': flow_while_cond_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};

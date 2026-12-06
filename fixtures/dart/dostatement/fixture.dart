import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  var n = 0;
  do {
    t(2);
    n++;
  } while (n < 2 && d());
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_do_first() {
  p('fixture.dart:16:6 flow_do_first');
  var x = 0;
  final c = 30;
  final u = 40;
  var n = 0;
  do {
    x = n == 0 ? source() : 20;
    n++;
  } while (n < 2 && c >= 0 && d());
  sink(x);
}

void flow_do_repeat() {
  p('fixture.dart:29:6 flow_do_repeat');
  var x = 0;
  final c = 30;
  final u = 40;
  var n = 0;
  do {
    x = n == 0 ? 10 : source();
    n++;
  } while (n < 2 && c >= 0 && d());
  sink(x);
}

void flow_do_cond() {
  p('fixture.dart:42:6 flow_do_cond');
  var x = 0;
  final c = source();
  final u = 40;
  var n = 0;
  do {
    x = n == 0 ? 10 : 20;
    n++;
  } while (n < 2 && c >= 0 && d());
  sink(x);
}

void flow_do_first_string() {
  p('fixture.dart:55:6 flow_do_first_string');
  var x = "";
  final c = 30;
  final u = "c40";
  var n = 0;
  do {
    x = n == 0 ? sourceString() : "c20";
    n++;
  } while (n < 2 && c >= 0 && d());
  sinkString(x);
}

void flow_do_repeat_string() {
  p('fixture.dart:68:6 flow_do_repeat_string');
  var x = "";
  final c = 30;
  final u = "c40";
  var n = 0;
  do {
    x = n == 0 ? "c10" : sourceString();
    n++;
  } while (n < 2 && c >= 0 && d());
  sinkString(x);
}

void flow_do_cond_string() {
  p('fixture.dart:81:6 flow_do_cond_string');
  var x = "";
  final c = source();
  final u = "c40";
  var n = 0;
  do {
    x = n == 0 ? "c10" : "c20";
    n++;
  } while (n < 2 && c >= 0 && d());
  sinkString(x);
}

void ctrl_1() {
  p('fixture.dart:94:6 ctrl_1');
  var x = 0;
  final c = 30;
  final u = source();
  var n = 0;
  do {
    x = n == 0 ? 10 : 20;
    n++;
  } while (n < 2 && c >= 0 && d());
  sink(x);
}

void ctrl_2() {
  p('fixture.dart:107:6 ctrl_2');
  var x = "";
  final c = 30;
  final u = sourceString();
  var n = 0;
  do {
    x = n == 0 ? "c10" : "c20";
    n++;
  } while (n < 2 && c >= 0 && d());
  sinkString(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_do_first': flow_do_first, 'flow_do_repeat': flow_do_repeat, 'flow_do_cond': flow_do_cond, 'flow_do_first_string': flow_do_first_string, 'flow_do_repeat_string': flow_do_repeat_string, 'flow_do_cond_string': flow_do_cond_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};

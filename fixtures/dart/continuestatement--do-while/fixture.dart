import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // continue in a do-while goes to the condition, not to the top of the body.
  var n = 0;
  do {
    n++;
    t(2);
    if (d()) {
      t(3);
      continue;
    }
    t(4);
  } while (n < 2 && d());
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_continue_do_after() {
  p('fixture.dart:22:6 flow_continue_do_after');
  var x = 10;
  final c = 30;
  final u = 40;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = source();
  } while (n < 2);
  sink(x);
}

void flow_continue_do_all() {
  p('fixture.dart:38:6 flow_continue_do_all');
  var x = source();
  final c = 30;
  final u = 40;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = 20;
  } while (n < 2);
  sink(x);
}

void flow_continue_do_cond() {
  p('fixture.dart:54:6 flow_continue_do_cond');
  var x = 10;
  final c = source();
  final u = 40;
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = 20;
  } while (n < 2);
  sink(x);
}

void flow_continue_do_after_string() {
  p('fixture.dart:70:6 flow_continue_do_after_string');
  var x = "c10";
  final c = 30;
  final u = "c40";
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = sourceString();
  } while (n < 2);
  sinkString(x);
}

void flow_continue_do_all_string() {
  p('fixture.dart:86:6 flow_continue_do_all_string');
  var x = sourceString();
  final c = 30;
  final u = "c40";
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = "c20";
  } while (n < 2);
  sinkString(x);
}

void flow_continue_do_cond_string() {
  p('fixture.dart:102:6 flow_continue_do_cond_string');
  var x = "c10";
  final c = source();
  final u = "c40";
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = "c20";
  } while (n < 2);
  sinkString(x);
}

void ctrl_1() {
  p('fixture.dart:118:6 ctrl_1');
  var x = 10;
  final c = 30;
  final u = source();
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = 20;
  } while (n < 2);
  sink(x);
}

void ctrl_2() {
  p('fixture.dart:134:6 ctrl_2');
  var x = "c10";
  final c = 30;
  final u = sourceString();
  var n = 0;
  do {
    n++;
    if (c >= 0 && d()) {
      continue;
    }
    x = "c20";
  } while (n < 2);
  sinkString(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_continue_do_after': flow_continue_do_after, 'flow_continue_do_all': flow_continue_do_all, 'flow_continue_do_cond': flow_continue_do_cond, 'flow_continue_do_after_string': flow_continue_do_after_string, 'flow_continue_do_all_string': flow_continue_do_all_string, 'flow_continue_do_cond_string': flow_continue_do_cond_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};

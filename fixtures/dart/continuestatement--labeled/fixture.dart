import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  var i = 0;
  outer:
  while (i < 2) {
    i++;
    t(2);
    for (var j = 0; j < 2; j++) {
      t(3);
      if (d()) {
        continue outer;
      }
      t(4);
    }
    t(5);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_continue_inner() {
  p('fixture.dart:25:6 flow_continue_inner');
  var x = 10;
  final c = 40;
  final u = 50;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = source();
    }
    x = 30;
  }
  sink(x);
}

void flow_continue_outer_tail() {
  p('fixture.dart:43:6 flow_continue_outer_tail');
  var x = 10;
  final c = 40;
  final u = 50;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = 20;
    }
    x = source();
  }
  sink(x);
}

void flow_continue_outer_all() {
  p('fixture.dart:61:6 flow_continue_outer_all');
  var x = source();
  final c = 40;
  final u = 50;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = 20;
    }
    x = 30;
  }
  sink(x);
}

void flow_continue_outer_cond() {
  p('fixture.dart:79:6 flow_continue_outer_cond');
  var x = 10;
  final c = source();
  final u = 50;
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = 20;
    }
    x = 30;
  }
  sink(x);
}

void ctrl_1() {
  p('fixture.dart:97:6 ctrl_1');
  var x = 10;
  final c = 40;
  final u = source();
  outer:
  for (var i = 0; i < 2; i++) {
    for (var j = 0; j < 2; j++) {
      if (c >= 0 && d()) {
        continue outer;
      }
      x = 20;
    }
    x = 30;
  }
  sink(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_continue_inner': flow_continue_inner, 'flow_continue_outer_tail': flow_continue_outer_tail, 'flow_continue_outer_all': flow_continue_outer_all, 'flow_continue_outer_cond': flow_continue_outer_cond, 'ctrl_1': ctrl_1};

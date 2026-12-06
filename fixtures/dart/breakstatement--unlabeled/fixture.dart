import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  var n = 0;
  while (n < 2 && d()) {
    t(2);
    if (d()) {
      t(3);
      break;
    }
    t(4);
    n++;
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_break_after() {
  p('fixture.dart:21:6 flow_break_after');
  var x = 10;
  final c = 30;
  final u = 40;
  for (var i = 0; i < 2; i++) {
    if (c >= 0 && d()) {
      break;
    }
    x = source();
  }
  sink(x);
}

void flow_break_first() {
  p('fixture.dart:35:6 flow_break_first');
  var x = source();
  final c = 30;
  final u = 40;
  for (var i = 0; i < 2; i++) {
    if (c >= 0 && d()) {
      break;
    }
    x = 20;
  }
  sink(x);
}

void flow_break_cond() {
  p('fixture.dart:49:6 flow_break_cond');
  var x = 10;
  final c = source();
  final u = 40;
  for (var i = 0; i < 2; i++) {
    if (c >= 0 && d()) {
      break;
    }
    x = 20;
  }
  sink(x);
}

void ctrl_1() {
  p('fixture.dart:63:6 ctrl_1');
  var x = 10;
  final c = 30;
  final u = source();
  for (var i = 0; i < 2; i++) {
    if (c >= 0 && d()) {
      break;
    }
    x = 20;
  }
  sink(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_break_after': flow_break_after, 'flow_break_first': flow_break_first, 'flow_break_cond': flow_break_cond, 'ctrl_1': ctrl_1};

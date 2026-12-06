import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // No init, condition or update: only the break leaves.
  var n = 0;
  for (;;) {
    t(2);
    if (n >= 2 || d()) {
      t(3);
      break;
    }
    t(4);
    n++;
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_forempty_body() {
  p('fixture.dart:22:6 flow_forempty_body');
  var x = 10;
  final c = 30;
  final u = 40;
  var n = 0;
  for (;;) {
    if (n >= 2 || c < 0 || !d()) {
      break;
    }
    x = source();
    n++;
  }
  sink(x);
}

void flow_forempty_skip() {
  p('fixture.dart:38:6 flow_forempty_skip');
  var x = source();
  final c = 30;
  final u = 40;
  var n = 0;
  for (;;) {
    if (n >= 2 || c < 0 || !d()) {
      break;
    }
    x = 20;
    n++;
  }
  sink(x);
}

void flow_forempty_cond() {
  p('fixture.dart:54:6 flow_forempty_cond');
  var x = 10;
  final c = source();
  final u = 40;
  var n = 0;
  for (;;) {
    if (n >= 2 || c < 0 || !d()) {
      break;
    }
    x = 20;
    n++;
  }
  sink(x);
}

void ctrl_1() {
  p('fixture.dart:70:6 ctrl_1');
  var x = 10;
  final c = 30;
  final u = source();
  var n = 0;
  for (;;) {
    if (n >= 2 || c < 0 || !d()) {
      break;
    }
    x = 20;
    n++;
  }
  sink(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_forempty_body': flow_forempty_body, 'flow_forempty_skip': flow_forempty_skip, 'flow_forempty_cond': flow_forempty_cond, 'ctrl_1': ctrl_1};

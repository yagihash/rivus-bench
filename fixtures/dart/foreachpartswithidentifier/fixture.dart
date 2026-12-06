import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  int x = 0;
  for (x in [1, 2]) {
    t(2);
    if (d()) {
      t(3);
    }
  }
  t(4 + x);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_foreachid_first() {
  p('fixture.dart:19:6 flow_foreachid_first');
  final c = 30;
  final u = 40;
  var e = 0;
  for (e in [source(), 20]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(e);
}

void flow_foreachid_second() {
  p('fixture.dart:32:6 flow_foreachid_second');
  final c = 30;
  final u = 40;
  var e = 0;
  for (e in [10, source()]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(e);
}

void flow_foreachid_cond() {
  p('fixture.dart:45:6 flow_foreachid_cond');
  final c = source();
  final u = 40;
  var e = 0;
  for (e in [10, 20]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(e);
}

void ctrl_1() {
  p('fixture.dart:58:6 ctrl_1');
  final c = 30;
  final u = source();
  var e = 0;
  for (e in [10, 20]) {
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(e);
}

final Map<String, dynamic Function()> flowVariants = {'flow_foreachid_first': flow_foreachid_first, 'flow_foreachid_second': flow_foreachid_second, 'flow_foreachid_cond': flow_foreachid_cond, 'ctrl_1': ctrl_1};

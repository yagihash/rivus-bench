import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  try {
    t(2);
    if (d()) {
      throw 1;
    }
    t(3);
  } finally {
    t(4);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_finally_try() {
  p('fixture.dart:20:6 flow_finally_try');
  var x = 10;
  final c = 40;
  final u = 50;
  try {
    try {
      if (c >= 0 && d()) {
        throw 1;
      }
      x = source();
    } finally {
      if (d()) {
        x = 30;
      }
    }
  } catch (e) {
    // the throw ends here
  }
  sink(x);
}

void flow_finally_finally() {
  p('fixture.dart:42:6 flow_finally_finally');
  var x = 10;
  final c = 40;
  final u = 50;
  try {
    try {
      if (c >= 0 && d()) {
        throw 1;
      }
      x = 20;
    } finally {
      if (d()) {
        x = source();
      }
    }
  } catch (e) {
    // the throw ends here
  }
  sink(x);
}

void flow_finally_thrown() {
  p('fixture.dart:64:6 flow_finally_thrown');
  var x = source();
  final c = 40;
  final u = 50;
  try {
    try {
      if (c >= 0 && d()) {
        throw 1;
      }
      x = 20;
    } finally {
      if (d()) {
        x = 30;
      }
    }
  } catch (e) {
    // the throw ends here
  }
  sink(x);
}

void flow_finally_cond() {
  p('fixture.dart:86:6 flow_finally_cond');
  var x = 10;
  final c = source();
  final u = 50;
  try {
    try {
      if (c >= 0 && d()) {
        throw 1;
      }
      x = 20;
    } finally {
      if (d()) {
        x = 30;
      }
    }
  } catch (e) {
    // the throw ends here
  }
  sink(x);
}

void ctrl_1() {
  p('fixture.dart:108:6 ctrl_1');
  var x = 10;
  final c = 40;
  final u = source();
  try {
    try {
      if (c >= 0 && d()) {
        throw 1;
      }
      x = 20;
    } finally {
      if (d()) {
        x = 30;
      }
    }
  } catch (e) {
    // the throw ends here
  }
  sink(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_finally_try': flow_finally_try, 'flow_finally_finally': flow_finally_finally, 'flow_finally_thrown': flow_finally_thrown, 'flow_finally_cond': flow_finally_cond, 'ctrl_1': ctrl_1};

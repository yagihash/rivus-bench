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
  } catch (e) {
    t(4);
    if (d()) {
      throw 2;
    }
    t(5);
  } finally {
    t(6);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_cf_try() {
  p('fixture.dart:26:6 flow_cf_try');
  var x = 0;
  final c = 40;
  final u = 50;
  try {
    if (c >= 0 && d()) {
      throw 1;
    }
    x = source();
  } catch (e) {
    x = 20;
  } finally {
    if (d()) {
      x = 30;
    }
  }
  sink(x);
}

void flow_cf_catch() {
  p('fixture.dart:46:6 flow_cf_catch');
  var x = 0;
  final c = 40;
  final u = 50;
  try {
    if (c >= 0 && d()) {
      throw 1;
    }
    x = 10;
  } catch (e) {
    x = source();
  } finally {
    if (d()) {
      x = 30;
    }
  }
  sink(x);
}

void flow_cf_finally() {
  p('fixture.dart:66:6 flow_cf_finally');
  var x = 0;
  final c = 40;
  final u = 50;
  try {
    if (c >= 0 && d()) {
      throw 1;
    }
    x = 10;
  } catch (e) {
    x = 20;
  } finally {
    if (d()) {
      x = source();
    }
  }
  sink(x);
}

void flow_cf_cond() {
  p('fixture.dart:86:6 flow_cf_cond');
  var x = 0;
  final c = source();
  final u = 50;
  try {
    if (c >= 0 && d()) {
      throw 1;
    }
    x = 10;
  } catch (e) {
    x = 20;
  } finally {
    if (d()) {
      x = 30;
    }
  }
  sink(x);
}

void ctrl_1() {
  p('fixture.dart:106:6 ctrl_1');
  var x = 0;
  final c = 40;
  final u = source();
  try {
    if (c >= 0 && d()) {
      throw 1;
    }
    x = 10;
  } catch (e) {
    x = 20;
  } finally {
    if (d()) {
      x = 30;
    }
  }
  sink(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_cf_try': flow_cf_try, 'flow_cf_catch': flow_cf_catch, 'flow_cf_finally': flow_cf_finally, 'flow_cf_cond': flow_cf_cond, 'ctrl_1': ctrl_1};

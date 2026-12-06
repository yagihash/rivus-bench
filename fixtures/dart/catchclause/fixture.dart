import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // Clauses are tried in order: the first whose type matches takes the error.
  try {
    t(2);
    if (d()) {
      throw 1;
    }
    if (d()) {
      throw 'a';
    }
    t(3);
  } on num catch (e) {
    t(4);
  } on int catch (e) {
    t(5);
  } catch (e) {
    t(6);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_catch_int() {
  p('fixture.dart:28:6 flow_catch_int');
  var x = 10;
  final c = 40;
  final u = 50;
  try {
    if (c >= 0 && d()) {
      throw source();
    }
    if (d()) {
      throw 'a';
    }
  } on String catch (e) {
    x = 20;
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void flow_catch_string() {
  p('fixture.dart:48:6 flow_catch_string');
  var x = 10;
  final c = 40;
  final u = 50;
  try {
    if (c >= 0 && d()) {
      throw 30;
    }
    if (d()) {
      throw 'a';
    }
  } on String catch (e) {
    x = source();
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void flow_catch_skip() {
  p('fixture.dart:68:6 flow_catch_skip');
  var x = source();
  final c = 40;
  final u = 50;
  try {
    if (c >= 0 && d()) {
      throw 30;
    }
    if (d()) {
      throw 'a';
    }
  } on String catch (e) {
    x = 20;
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void flow_catch_cond() {
  p('fixture.dart:88:6 flow_catch_cond');
  var x = 10;
  final c = source();
  final u = 50;
  try {
    if (c >= 0 && d()) {
      throw 30;
    }
    if (d()) {
      throw 'a';
    }
  } on String catch (e) {
    x = 20;
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void ctrl_1() {
  p('fixture.dart:108:6 ctrl_1');
  var x = 10;
  final c = 40;
  final u = source();
  try {
    if (c >= 0 && d()) {
      throw 30;
    }
    if (d()) {
      throw 'a';
    }
  } on String catch (e) {
    x = 20;
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_catch_int': flow_catch_int, 'flow_catch_string': flow_catch_string, 'flow_catch_skip': flow_catch_skip, 'flow_catch_cond': flow_catch_cond, 'ctrl_1': ctrl_1};

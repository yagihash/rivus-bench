import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // The third throw has no clause that takes a double: the run ends with the throw.
  try {
    t(2);
    if (d()) {
      throw 1;
    }
    if (d()) {
      throw 'a';
    }
    if (d()) {
      throw 1.5;
    }
    t(3);
  } on int {
    t(4);
  } on String catch (e) {
    t(5);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_thrown_param() {
  p('fixture.dart:29:6 flow_thrown_param');
  var x = 10;
  final c = 30;
  final u = 40;
  try {
    if (c >= 0 && d()) {
      throw source();
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void flow_thrown_skip() {
  p('fixture.dart:44:6 flow_thrown_skip');
  var x = source();
  final c = 30;
  final u = 40;
  try {
    if (c >= 0 && d()) {
      throw 20;
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void flow_thrown_cond() {
  p('fixture.dart:59:6 flow_thrown_cond');
  var x = 10;
  final c = source();
  final u = 40;
  try {
    if (c >= 0 && d()) {
      throw 20;
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void flow_thrown_param_string() {
  p('fixture.dart:74:6 flow_thrown_param_string');
  var x = "c10";
  final c = 30;
  final u = "c40";
  try {
    if (c >= 0 && d()) {
      throw sourceString();
    }
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

void flow_thrown_skip_string() {
  p('fixture.dart:89:6 flow_thrown_skip_string');
  var x = sourceString();
  final c = 30;
  final u = "c40";
  try {
    if (c >= 0 && d()) {
      throw "c20";
    }
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

void flow_thrown_cond_string() {
  p('fixture.dart:104:6 flow_thrown_cond_string');
  var x = "c10";
  final c = source();
  final u = "c40";
  try {
    if (c >= 0 && d()) {
      throw "c20";
    }
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

void ctrl_1() {
  p('fixture.dart:119:6 ctrl_1');
  var x = 10;
  final c = 30;
  final u = source();
  try {
    if (c >= 0 && d()) {
      throw 20;
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void ctrl_2() {
  p('fixture.dart:134:6 ctrl_2');
  var x = "c10";
  final c = 30;
  final u = sourceString();
  try {
    if (c >= 0 && d()) {
      throw "c20";
    }
  } on String catch (e) {
    x = e;
  }
  sinkString(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_thrown_param': flow_thrown_param, 'flow_thrown_skip': flow_thrown_skip, 'flow_thrown_cond': flow_thrown_cond, 'flow_thrown_param_string': flow_thrown_param_string, 'flow_thrown_skip_string': flow_thrown_skip_string, 'flow_thrown_cond_string': flow_thrown_cond_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};

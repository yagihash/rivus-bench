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
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_try_assign() {
  p('fixture.dart:20:6 flow_try_assign');
  int x;
  final c = 40;
  final u = 50;
  try {
    x = source();
    if (c >= 0 && d()) {
      throw 20;
    }
  } catch (e) {
    x = 30;
  }
  sink(x);
}

void flow_catch_assign() {
  p('fixture.dart:36:6 flow_catch_assign');
  int x;
  final c = 40;
  final u = 50;
  try {
    x = 10;
    if (c >= 0 && d()) {
      throw 20;
    }
  } catch (e) {
    x = source();
  }
  sink(x);
}

void flow_try_cond() {
  p('fixture.dart:52:6 flow_try_cond');
  int x;
  final c = source();
  final u = 50;
  try {
    x = 10;
    if (c >= 0 && d()) {
      throw 20;
    }
  } catch (e) {
    x = 30;
  }
  sink(x);
}

void flow_try_assign_string() {
  p('fixture.dart:68:6 flow_try_assign_string');
  String x;
  final c = 40;
  final u = "c50";
  try {
    x = sourceString();
    if (c >= 0 && d()) {
      throw "c20";
    }
  } catch (e) {
    x = "c30";
  }
  sinkString(x);
}

void flow_catch_assign_string() {
  p('fixture.dart:84:6 flow_catch_assign_string');
  String x;
  final c = 40;
  final u = "c50";
  try {
    x = "c10";
    if (c >= 0 && d()) {
      throw "c20";
    }
  } catch (e) {
    x = sourceString();
  }
  sinkString(x);
}

void flow_try_cond_string() {
  p('fixture.dart:100:6 flow_try_cond_string');
  String x;
  final c = source();
  final u = "c50";
  try {
    x = "c10";
    if (c >= 0 && d()) {
      throw "c20";
    }
  } catch (e) {
    x = "c30";
  }
  sinkString(x);
}

void ctrl_1() {
  p('fixture.dart:116:6 ctrl_1');
  int x;
  final c = 40;
  final u = source();
  try {
    x = 10;
    if (c >= 0 && d()) {
      throw 20;
    }
  } catch (e) {
    x = 30;
  }
  sink(x);
}

void ctrl_2() {
  p('fixture.dart:132:6 ctrl_2');
  String x;
  final c = 40;
  final u = sourceString();
  try {
    x = "c10";
    if (c >= 0 && d()) {
      throw "c20";
    }
  } catch (e) {
    x = "c30";
  }
  sinkString(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_try_assign': flow_try_assign, 'flow_catch_assign': flow_catch_assign, 'flow_try_cond': flow_try_cond, 'flow_try_assign_string': flow_try_assign_string, 'flow_catch_assign_string': flow_catch_assign_string, 'flow_try_cond_string': flow_try_cond_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};

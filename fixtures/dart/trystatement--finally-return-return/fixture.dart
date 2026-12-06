import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // A return in finally replaces the value of an earlier return.
  final r = g();
  t(r);
  t(9);
}

int g() {
  p('fixture.dart:12:5 g');
  try {
    t(2);
    if (d()) {
      return 3;
    }
    t(4);
  } finally {
    t(5);
    if (d()) {
      // ignore: control_flow_in_finally
      return 6;
    }
    t(7);
  }
  return 8;
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int gflow_frr_try(int a, int b, int e, int c) {
  p('fixture.dart:33:5 gflow_frr_try');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frr_try() {
  p('fixture.dart:48:6 flow_frr_try');
  final a = source();
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  final r = gflow_frr_try(a, b, e, c);
  sink(r);
}

int gflow_frr_finally(int a, int b, int e, int c) {
  p('fixture.dart:59:5 gflow_frr_finally');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frr_finally() {
  p('fixture.dart:74:6 flow_frr_finally');
  final a = 10;
  final b = source();
  final e = 30;
  final c = 40;
  final u = 50;
  final r = gflow_frr_finally(a, b, e, c);
  sink(r);
}

int gflow_frr_end(int a, int b, int e, int c) {
  p('fixture.dart:85:5 gflow_frr_end');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frr_end() {
  p('fixture.dart:100:6 flow_frr_end');
  final a = 10;
  final b = 20;
  final e = source();
  final c = 40;
  final u = 50;
  final r = gflow_frr_end(a, b, e, c);
  sink(r);
}

int gflow_frr_cond(int a, int b, int e, int c) {
  p('fixture.dart:111:5 gflow_frr_cond');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frr_cond() {
  p('fixture.dart:126:6 flow_frr_cond');
  final a = 10;
  final b = 20;
  final e = 30;
  final c = source();
  final u = 50;
  final r = gflow_frr_cond(a, b, e, c);
  sink(r);
}

String gflow_frr_try_string(String a, String b, String e, int c) {
  p('fixture.dart:137:8 gflow_frr_try_string');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frr_try_string() {
  p('fixture.dart:152:6 flow_frr_try_string');
  final a = sourceString();
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = "c50";
  final r = gflow_frr_try_string(a, b, e, c);
  sinkString(r);
}

String gflow_frr_finally_string(String a, String b, String e, int c) {
  p('fixture.dart:163:8 gflow_frr_finally_string');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frr_finally_string() {
  p('fixture.dart:178:6 flow_frr_finally_string');
  final a = "c10";
  final b = sourceString();
  final e = "c30";
  final c = 40;
  final u = "c50";
  final r = gflow_frr_finally_string(a, b, e, c);
  sinkString(r);
}

String gflow_frr_end_string(String a, String b, String e, int c) {
  p('fixture.dart:189:8 gflow_frr_end_string');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frr_end_string() {
  p('fixture.dart:204:6 flow_frr_end_string');
  final a = "c10";
  final b = "c20";
  final e = sourceString();
  final c = 40;
  final u = "c50";
  final r = gflow_frr_end_string(a, b, e, c);
  sinkString(r);
}

String gflow_frr_cond_string(String a, String b, String e, int c) {
  p('fixture.dart:215:8 gflow_frr_cond_string');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frr_cond_string() {
  p('fixture.dart:230:6 flow_frr_cond_string');
  final a = "c10";
  final b = "c20";
  final e = "c30";
  final c = source();
  final u = "c50";
  final r = gflow_frr_cond_string(a, b, e, c);
  sinkString(r);
}

int gctrl_1(int a, int b, int e, int c) {
  p('fixture.dart:241:5 gctrl_1');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void ctrl_1() {
  p('fixture.dart:256:6 ctrl_1');
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = source();
  final r = gctrl_1(a, b, e, c);
  sink(r);
}

String gctrl_2(String a, String b, String e, int c) {
  p('fixture.dart:267:8 gctrl_2');
  try {
    if (c >= 0 && d()) {
      return a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void ctrl_2() {
  p('fixture.dart:282:6 ctrl_2');
  final a = "c10";
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = sourceString();
  final r = gctrl_2(a, b, e, c);
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_frr_try': flow_frr_try, 'flow_frr_finally': flow_frr_finally, 'flow_frr_end': flow_frr_end, 'flow_frr_cond': flow_frr_cond, 'flow_frr_try_string': flow_frr_try_string, 'flow_frr_finally_string': flow_frr_finally_string, 'flow_frr_end_string': flow_frr_end_string, 'flow_frr_cond_string': flow_frr_cond_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};

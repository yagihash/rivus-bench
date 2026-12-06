import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // A return in finally ends the function and drops the throw that was on its way.
  try {
    final r = g();
    t(r);
  } catch (e) {
    t(8);
  }
  t(9);
}

int g() {
  p('fixture.dart:16:5 g');
  try {
    t(2);
    if (d()) {
      throw 1;
    }
    t(3);
  } finally {
    t(4);
    if (d()) {
      // ignore: control_flow_in_finally
      return 5;
    }
    t(6);
  }
  return 7;
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

int gflow_frt_thrown(int a, int b, int e, int c) {
  p('fixture.dart:37:5 gflow_frt_thrown');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frt_thrown() {
  p('fixture.dart:52:6 flow_frt_thrown');
  var x = 0;
  final a = source();
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  try {
    final r = gflow_frt_thrown(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

int gflow_frt_finally(int a, int b, int e, int c) {
  p('fixture.dart:69:5 gflow_frt_finally');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frt_finally() {
  p('fixture.dart:84:6 flow_frt_finally');
  var x = 0;
  final a = 10;
  final b = source();
  final e = 30;
  final c = 40;
  final u = 50;
  try {
    final r = gflow_frt_finally(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

int gflow_frt_end(int a, int b, int e, int c) {
  p('fixture.dart:101:5 gflow_frt_end');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frt_end() {
  p('fixture.dart:116:6 flow_frt_end');
  var x = 0;
  final a = 10;
  final b = 20;
  final e = source();
  final c = 40;
  final u = 50;
  try {
    final r = gflow_frt_end(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

int gflow_frt_cond(int a, int b, int e, int c) {
  p('fixture.dart:133:5 gflow_frt_cond');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frt_cond() {
  p('fixture.dart:148:6 flow_frt_cond');
  var x = 0;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = source();
  final u = 50;
  try {
    final r = gflow_frt_cond(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

String gflow_frt_thrown_string(String a, String b, String e, int c) {
  p('fixture.dart:165:8 gflow_frt_thrown_string');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frt_thrown_string() {
  p('fixture.dart:180:6 flow_frt_thrown_string');
  var x = "";
  final a = sourceString();
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = "c50";
  try {
    final r = gflow_frt_thrown_string(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as String;
  }
  sinkString(x);
}

String gflow_frt_finally_string(String a, String b, String e, int c) {
  p('fixture.dart:197:8 gflow_frt_finally_string');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frt_finally_string() {
  p('fixture.dart:212:6 flow_frt_finally_string');
  var x = "";
  final a = "c10";
  final b = sourceString();
  final e = "c30";
  final c = 40;
  final u = "c50";
  try {
    final r = gflow_frt_finally_string(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as String;
  }
  sinkString(x);
}

String gflow_frt_end_string(String a, String b, String e, int c) {
  p('fixture.dart:229:8 gflow_frt_end_string');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frt_end_string() {
  p('fixture.dart:244:6 flow_frt_end_string');
  var x = "";
  final a = "c10";
  final b = "c20";
  final e = sourceString();
  final c = 40;
  final u = "c50";
  try {
    final r = gflow_frt_end_string(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as String;
  }
  sinkString(x);
}

String gflow_frt_cond_string(String a, String b, String e, int c) {
  p('fixture.dart:261:8 gflow_frt_cond_string');
  try {
    if (c >= 0 && d()) {
      throw a;
    }
  } finally {
    if (d()) {
      // ignore: control_flow_in_finally
      return b;
    }
  }
  return e;
}

void flow_frt_cond_string() {
  p('fixture.dart:276:6 flow_frt_cond_string');
  var x = "";
  final a = "c10";
  final b = "c20";
  final e = "c30";
  final c = source();
  final u = "c50";
  try {
    final r = gflow_frt_cond_string(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as String;
  }
  sinkString(x);
}

int gctrl_1(int a, int b, int e, int c) {
  p('fixture.dart:293:5 gctrl_1');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:308:6 ctrl_1');
  var x = 0;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = source();
  try {
    final r = gctrl_1(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

String gctrl_2(String a, String b, String e, int c) {
  p('fixture.dart:325:8 gctrl_2');
  try {
    if (c >= 0 && d()) {
      throw a;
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
  p('fixture.dart:340:6 ctrl_2');
  var x = "";
  final a = "c10";
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = sourceString();
  try {
    final r = gctrl_2(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as String;
  }
  sinkString(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_frt_thrown': flow_frt_thrown, 'flow_frt_finally': flow_frt_finally, 'flow_frt_end': flow_frt_end, 'flow_frt_cond': flow_frt_cond, 'flow_frt_thrown_string': flow_frt_thrown_string, 'flow_frt_finally_string': flow_frt_finally_string, 'flow_frt_end_string': flow_frt_end_string, 'flow_frt_cond_string': flow_frt_cond_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};

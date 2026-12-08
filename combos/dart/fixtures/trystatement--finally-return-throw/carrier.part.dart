part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  var x = 0;
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  try {
    final r = gflow_frt_thrown__file(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:20:6 ctxFileI');
  var x = 0;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  try {
    final r = gflow_frt_cond__file(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:37:6 ctxFileC');
  var x = 0;
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  try {
    final r = gctrl_1__file(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as int;
  }
  sink(x);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:54:6 ctxFileSE');
  var x = "";
  final a = ctxSrc;
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = "c50";
  try {
    final r = gflow_frt_thrown_string__file(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as String;
  }
  sinkString(x);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:71:6 ctxFileSC');
  var x = "";
  final a = "c10";
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = ctxSrc;
  try {
    final r = gctrl_2__file(a, b, e, c);
    x = r;
  } catch (err) {
    x = err as String;
  }
  sinkString(x);
}

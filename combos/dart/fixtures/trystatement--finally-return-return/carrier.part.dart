part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final a = ctxSrc;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = 50;
  final r = gflow_frr_try__file(a, b, e, c);
  sink(r);
}

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:14:6 ctxFileI');
  final a = 10;
  final b = 20;
  final e = 30;
  final c = ctxSrc;
  final u = 50;
  final r = gflow_frr_cond__file(a, b, e, c);
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:25:6 ctxFileC');
  final a = 10;
  final b = 20;
  final e = 30;
  final c = 40;
  final u = ctxSrc;
  final r = gctrl_1__file(a, b, e, c);
  sink(r);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:36:6 ctxFileSE');
  final a = ctxSrc;
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = "c50";
  final r = gflow_frr_try_string__file(a, b, e, c);
  sinkString(r);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:47:6 ctxFileSC');
  final a = "c10";
  final b = "c20";
  final e = "c30";
  final c = 40;
  final u = ctxSrc;
  final r = gctrl_2__file(a, b, e, c);
  sinkString(r);
}

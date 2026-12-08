part of 'fixture.dart';

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileI');
  final u = 30;
  final l0 = ctxSrc;
  final r0 = 20;
  final l = kflow_left__file(l0);
  final rr = kflow_left__file(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:14:6 ctxFileC');
  final u = ctxSrc;
  final l0 = 10;
  final r0 = 20;
  final l = kctrl_1__file(l0);
  final rr = kctrl_1__file(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}

void ctxFileSI(String ctxSrc) {
  p('carrier.part.dart:25:6 ctxFileSI');
  final u = "c30";
  final l0 = ctxSrc;
  final r0 = "c20";
  final l = kflow_left_string__file(l0);
  final rr = kflow_left_string__file(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:36:6 ctxFileSC');
  final u = ctxSrc;
  final l0 = "c10";
  final r0 = "c20";
  final l = kctrl_2__file(l0);
  final rr = kctrl_2__file(r0);
  final r = l == rr;
  sink(r ? 1 : 0);
}

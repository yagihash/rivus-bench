part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final u = 40;
  final r = fflow_return_early__file(a, b, c);
  sink(r);
}

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:13:6 ctxFileI');
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 40;
  final r = fflow_return_cond__file(a, b, c);
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:23:6 ctxFileC');
  final a = 10;
  final b = 20;
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_1__file(a, b, c);
  sink(r);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:33:6 ctxFileSE');
  final a = ctxSrc;
  final b = "c20";
  final c = 30;
  final u = "c40";
  final r = fflow_return_early_string__file(a, b, c);
  sinkString(r);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:43:6 ctxFileSC');
  final a = "c10";
  final b = "c20";
  final c = 30;
  final u = ctxSrc;
  final r = fctrl_2__file(a, b, c);
  sinkString(r);
}

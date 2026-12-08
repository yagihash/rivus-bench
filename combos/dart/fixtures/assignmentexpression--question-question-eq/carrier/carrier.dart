import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  final c = 30;
  final u = 40;
  int? x = c >= 0 && d() ? ctxSrc : null;
  x ??= 20;
  sink(x);
}

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:12:6 ctxPkgI');
  final c = ctxSrc;
  final u = 40;
  int? x = c >= 0 && d() ? 10 : null;
  x ??= 20;
  sink(x);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:21:6 ctxPkgC');
  final c = 30;
  final u = ctxSrc;
  int? x = c >= 0 && d() ? 10 : null;
  x ??= 20;
  sink(x);
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:30:6 ctxPkgSE');
  final c = 30;
  final u = "c40";
  String? x = c >= 0 && d() ? ctxSrc : null;
  x ??= "c20";
  sinkString(x);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:39:6 ctxPkgSC');
  final c = 30;
  final u = ctxSrc;
  String? x = c >= 0 && d() ? "c10" : null;
  x ??= "c20";
  sinkString(x);
}

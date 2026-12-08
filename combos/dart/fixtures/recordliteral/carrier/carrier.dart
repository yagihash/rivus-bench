import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final r = (a, b);
  sink(r.$1 * 2 + r.$2);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:12:6 ctxPkgC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final r = (a, b);
  sink(r.$1 * 2 + r.$2);
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:21:6 ctxPkgSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final r = (a, b);
  sinkString(r.$1 * 2 + r.$2);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:30:6 ctxPkgSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final r = (a, b);
  sinkString(r.$1 * 2 + r.$2);
}

import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final s = <int>{a, b};
  sink(s.first * 2 + s.last);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:12:6 ctxPkgC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final s = <int>{a, b};
  sink(s.first * 2 + s.last);
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:21:6 ctxPkgSE');
  final u = "c30";
  final a = ctxSrc;
  final b = "c20";
  final s = <String>{a, b};
  sinkString(s.first * 2 + s.last);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:30:6 ctxPkgSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final s = <String>{a, b};
  sinkString(s.first * 2 + s.last);
}

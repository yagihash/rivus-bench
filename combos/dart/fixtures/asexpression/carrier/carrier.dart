import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  final u = 20;
  final Object o = ctxSrc;
  final x = o as int;
  sink(x);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:11:6 ctxPkgC');
  final u = ctxSrc;
  final Object o = 10;
  final x = o as int;
  sink(x);
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:19:6 ctxPkgSE');
  final u = "c20";
  final Object o = ctxSrc;
  final x = o as String;
  sinkString(x);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:27:6 ctxPkgSC');
  final u = ctxSrc;
  final Object o = "c10";
  final x = o as String;
  sinkString(x);
}

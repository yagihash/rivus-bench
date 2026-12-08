import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  final u = 20;
  final int? n = ctxSrc;
  final x = n!;
  sink(x);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:11:6 ctxPkgC');
  final u = ctxSrc;
  final int? n = 10;
  final x = n!;
  sink(x);
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:19:6 ctxPkgSE');
  final u = "c20";
  final String? n = ctxSrc;
  final x = n!;
  sinkString(x);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:27:6 ctxPkgSC');
  final u = ctxSrc;
  final String? n = "c10";
  final x = n!;
  sinkString(x);
}

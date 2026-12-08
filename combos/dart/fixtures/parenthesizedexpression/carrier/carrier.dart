import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  final u = 20;
  final x = (ctxSrc);
  sink(x);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:10:6 ctxPkgC');
  final u = ctxSrc;
  final x = (10);
  sink(x);
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:17:6 ctxPkgSE');
  final u = "c20";
  final x = (ctxSrc);
  sinkString(x);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:24:6 ctxPkgSC');
  final u = ctxSrc;
  final x = ("c10");
  sinkString(x);
}

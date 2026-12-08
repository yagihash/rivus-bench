import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  final u = 20;
  var x = ctxSrc, y = x;
  sink(y);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:10:6 ctxPkgC');
  final u = ctxSrc;
  var x = 10, y = x;
  sink(y);
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:17:6 ctxPkgSE');
  final u = "c20";
  var x = ctxSrc, y = x;
  sinkString(y);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:24:6 ctxPkgSC');
  final u = ctxSrc;
  var x = "c10", y = x;
  sinkString(y);
}

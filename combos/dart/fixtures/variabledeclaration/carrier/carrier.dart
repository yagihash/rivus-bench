import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  var x = ctxSrc, y = 20;
  sink(x);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:9:6 ctxPkgC');
  var x = 10, y = ctxSrc;
  sink(x);
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:15:6 ctxPkgSE');
  var x = ctxSrc, y = "c20";
  sinkString(x);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:21:6 ctxPkgSC');
  var x = "c10", y = ctxSrc;
  sinkString(x);
}

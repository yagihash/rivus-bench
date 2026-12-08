import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  var a = 10;
  var b = ctxSrc;
  final u = 30;
  (a, b) = (b, a);
  sink(a);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:12:6 ctxPkgC');
  var a = 10;
  var b = 20;
  final u = ctxSrc;
  (a, b) = (b, a);
  sink(a);
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:21:6 ctxPkgSE');
  var a = "c10";
  var b = ctxSrc;
  final u = "c30";
  (a, b) = (b, a);
  sinkString(a);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:30:6 ctxPkgSC');
  var a = "c10";
  var b = "c20";
  final u = ctxSrc;
  (a, b) = (b, a);
  sinkString(a);
}

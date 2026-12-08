import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  final u = 30;
  var x = ctxSrc;
  x += 20;
  sink(x);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:11:6 ctxPkgC');
  final u = ctxSrc;
  var x = 10;
  x += 20;
  sink(x);
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:19:6 ctxPkgSE');
  final u = "c30";
  var x = ctxSrc;
  x += "c20";
  sinkString(x);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:27:6 ctxPkgSC');
  final u = ctxSrc;
  var x = "c10";
  x += "c20";
  sinkString(x);
}

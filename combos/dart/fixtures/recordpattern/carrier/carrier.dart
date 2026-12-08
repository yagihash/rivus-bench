import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  final r = (10, x: ctxSrc);
  final u = 30;
  var (_, x: b) = r;
  sink(b);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:11:6 ctxPkgC');
  final r = (10, x: 20);
  final u = ctxSrc;
  var (_, x: b) = r;
  sink(b);
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:19:6 ctxPkgSE');
  final r = ("c10", x: ctxSrc);
  final u = "c30";
  var (_, x: b) = r;
  sinkString(b);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:27:6 ctxPkgSC');
  final r = ("c10", x: "c20");
  final u = ctxSrc;
  var (_, x: b) = r;
  sinkString(b);
}

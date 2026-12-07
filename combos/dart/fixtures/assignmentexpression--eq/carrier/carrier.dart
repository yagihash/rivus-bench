import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  final u = 30;
  final a = 10;
  final b = ctxSrc;
  var x = a;
  x = b;
  sink(x);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:13:6 ctxPkgC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  var x = a;
  x = b;
  sink(x);
}

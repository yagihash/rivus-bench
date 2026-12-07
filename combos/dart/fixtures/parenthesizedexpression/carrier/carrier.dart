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

import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  final c = 30;
  final u = 40;
  final x = (c >= 0 && d()) ? ctxSrc : 20;
  sink(x);
}

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:11:6 ctxPkgI');
  final c = ctxSrc;
  final u = 40;
  final x = (c >= 0 && d()) ? 10 : 20;
  sink(x);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:19:6 ctxPkgC');
  final c = 30;
  final u = ctxSrc;
  final x = (c >= 0 && d()) ? 10 : 20;
  sink(x);
}

import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  final u = 30;
  final x = ctxSrc ~/ 20;
  final y = x.toInt();
  sink(y);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:11:6 ctxPkgC');
  final u = ctxSrc;
  final x = 10 ~/ 20;
  final y = x.toInt();
  sink(y);
}

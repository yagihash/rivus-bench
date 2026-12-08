import 'package:rivus_bench_rt/rt.dart';

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:5 ctxPkgE');
  final u = 30;
  final x = ctxSrc ~/ 20;
  final y = x.toInt();
  return y;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:11:5 ctxPkgC');
  final u = ctxSrc;
  final x = 10 ~/ 20;
  final y = x.toInt();
  return y;
}

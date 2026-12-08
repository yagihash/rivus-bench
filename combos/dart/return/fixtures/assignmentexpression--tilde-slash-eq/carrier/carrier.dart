import 'package:rivus_bench_rt/rt.dart';

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:5 ctxPkgE');
  final u = 30;
  num x = ctxSrc;
  x ~/= 20;
  final y = x.toInt();
  return y;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:12:5 ctxPkgC');
  final u = ctxSrc;
  num x = 10;
  x ~/= 20;
  final y = x.toInt();
  return y;
}

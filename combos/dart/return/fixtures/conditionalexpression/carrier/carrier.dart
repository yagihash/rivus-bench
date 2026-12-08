import 'package:rivus_bench_rt/rt.dart';

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:5 ctxPkgE');
  final c = 30;
  final u = 40;
  final x = (c >= 0 && d()) ? ctxSrc : 20;
  return x;
}

int ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:11:5 ctxPkgI');
  final c = ctxSrc;
  final u = 40;
  final x = (c >= 0 && d()) ? 10 : 20;
  return x;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:19:5 ctxPkgC');
  final c = 30;
  final u = ctxSrc;
  final x = (c >= 0 && d()) ? 10 : 20;
  return x;
}

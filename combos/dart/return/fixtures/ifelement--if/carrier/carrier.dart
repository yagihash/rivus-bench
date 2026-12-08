import 'package:rivus_bench_rt/rt.dart';

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:5 ctxPkgE');
  final c = 30;
  final u = 40;
  final l = [10, if (c >= 0 && d()) ctxSrc];
  return l.last;
}

int ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:11:5 ctxPkgI');
  final c = ctxSrc;
  final u = 40;
  final l = [10, if (c >= 0 && d()) 20];
  return l.last;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:19:5 ctxPkgC');
  final c = 30;
  final u = ctxSrc;
  final l = [10, if (c >= 0 && d()) 20];
  return l.last;
}

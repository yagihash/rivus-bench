import 'package:rivus_bench_rt/rt.dart';

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgI');
  final u = 30;
  final Object o1 = ctxSrc >= 0 ? 7 : 'n';
  final Object o2 = [7, 'n'][20 & 1];
  final r = (o1 is int ? 1 : 0) + (o2 is int ? 2 : 0);
  sink(r);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:12:6 ctxPkgC');
  final u = ctxSrc;
  final Object o1 = 10 >= 0 ? 7 : 'n';
  final Object o2 = [7, 'n'][20 & 1];
  final r = (o1 is int ? 1 : 0) + (o2 is int ? 2 : 0);
  sink(r);
}

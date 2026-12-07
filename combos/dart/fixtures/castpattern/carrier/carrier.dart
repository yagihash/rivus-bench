import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  final Object o = ctxSrc;
  final u = 20;
  if (o case var x as int) {
    sink(x);
  }
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:12:6 ctxPkgC');
  final Object o = 10;
  final u = ctxSrc;
  if (o case var x as int) {
    sink(x);
  }
}

import 'package:rivus_bench_rt/rt.dart';

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgI');
  final l = [10, ctxSrc];
  final u = 30;
  if (l case List(last: var v)) {
    sink(v);
  }
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:12:6 ctxPkgC');
  final l = [10, 20];
  final u = ctxSrc;
  if (l case List(last: var v)) {
    sink(v);
  }
}

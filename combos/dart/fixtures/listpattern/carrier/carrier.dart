import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  final l = [10, ctxSrc];
  final u = 30;
  if (l case [_, var x]) {
    sink(x);
  }
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:12:6 ctxPkgC');
  final l = [10, 20];
  final u = ctxSrc;
  if (l case [_, var x]) {
    sink(x);
  }
}

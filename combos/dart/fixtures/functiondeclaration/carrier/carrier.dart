import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  int pass(int v) {
    p('carrier/carrier.dart:5:7 pass');
    return v;
  }
  final a = ctxSrc;
  final u = 20;
  final r = pass(a);
  sink(r);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:15:6 ctxPkgC');
  int pass(int v) {
    p('carrier/carrier.dart:17:7 pass');
    return v;
  }
  final a = 10;
  final u = ctxSrc;
  final r = pass(a);
  sink(r);
}

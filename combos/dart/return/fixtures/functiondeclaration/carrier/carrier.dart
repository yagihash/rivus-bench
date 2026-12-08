import 'package:rivus_bench_rt/rt.dart';

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:5 ctxPkgE');
  int pass(int v) {
    p('carrier/carrier.dart:5:7 pass');
    return v;
  }
  final a = ctxSrc;
  final u = 20;
  final r = pass(a);
  return r;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:15:5 ctxPkgC');
  int pass(int v) {
    p('carrier/carrier.dart:17:7 pass');
    return v;
  }
  final a = 10;
  final u = ctxSrc;
  final r = pass(a);
  return r;
}

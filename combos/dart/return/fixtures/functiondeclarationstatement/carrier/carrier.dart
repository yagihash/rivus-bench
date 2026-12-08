import 'package:rivus_bench_rt/rt.dart';

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:5 ctxPkgE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  int pick(int v) {
    p('carrier/carrier.dart:8:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  return r;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:16:5 ctxPkgC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  int pick(int v) {
    p('carrier/carrier.dart:21:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  return r;
}

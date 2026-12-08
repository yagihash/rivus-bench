import 'package:rivus_bench_rt/rt.dart';

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:5 ctxPkgE');
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('carrier/carrier.dart:10:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  return r + n;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:19:5 ctxPkgC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('carrier/carrier.dart:26:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  return r + n;
}

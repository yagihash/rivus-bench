import 'package:rivus_bench_rt/rt.dart';

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:5 ctxPkgE');
  Iterable<int> gen(int v) sync* {
    p('carrier/carrier.dart:5:17 gen');
    yield v;
  }
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  return r;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:19:5 ctxPkgC');
  Iterable<int> gen(int v) sync* {
    p('carrier/carrier.dart:21:17 gen');
    yield v;
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  return r;
}

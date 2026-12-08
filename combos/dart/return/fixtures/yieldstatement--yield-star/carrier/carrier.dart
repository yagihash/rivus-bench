import 'package:rivus_bench_rt/rt.dart';

int ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:5 ctxPkgE');
  Iterable<int> inner(int v) sync* {
    p('carrier/carrier.dart:5:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('carrier/carrier.dart:9:17 outer');
    yield* inner(v);
  }
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  return r;
}

int ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:23:5 ctxPkgC');
  Iterable<int> inner(int v) sync* {
    p('carrier/carrier.dart:25:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('carrier/carrier.dart:29:17 outer');
    yield* inner(v);
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = outer(a);
  for (final x in ctxIt) {
    r = x;
  }
  return r;
}

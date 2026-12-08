part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  Iterable<int> inner(int v) sync* {
    p('carrier.part.dart:5:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('carrier.part.dart:9:17 outer');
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

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:23:5 ctxFileC');
  Iterable<int> inner(int v) sync* {
    p('carrier.part.dart:25:17 inner');
    yield v;
  }
  Iterable<int> outer(int v) sync* {
    p('carrier.part.dart:29:17 outer');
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

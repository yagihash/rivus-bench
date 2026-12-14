part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  Iterable<int> gen(int v) sync* {
    p('carrier.part.dart:5:17 gen');
    yield v;
  }
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  for (final x in gen(a)) {
    r = x;
  }
  return r;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:18:5 ctxFileC');
  Iterable<int> gen(int v) sync* {
    p('carrier.part.dart:20:17 gen');
    yield v;
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  for (final x in gen(a)) {
    r = x;
  }
  return r;
}

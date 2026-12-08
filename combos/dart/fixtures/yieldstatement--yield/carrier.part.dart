part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  Iterable<int> gen(int v) sync* {
    p('carrier.part.dart:5:17 gen');
    yield v;
  }
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:19:6 ctxFileC');
  Iterable<int> gen(int v) sync* {
    p('carrier.part.dart:21:17 gen');
    yield v;
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  sink(r);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:35:6 ctxFileSE');
  Iterable<String> gen(String v) sync* {
    p('carrier.part.dart:37:20 gen');
    yield v;
  }
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  final Iterable<String> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:51:6 ctxFileSC');
  Iterable<String> gen(String v) sync* {
    p('carrier.part.dart:53:20 gen');
    yield v;
  }
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  final Iterable<String> ctxIt = gen(a);
  for (final x in ctxIt) {
    r = x;
  }
  sinkString(r);
}

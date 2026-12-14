import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  Iterable<int> gen(int v) sync* {
    p('lib/lib/carrier.dart:5:17 gen');
    yield v;
  }
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  for (final x in gen(a)) {
    r = x;
  }
  sink(r);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:18:6 ctxXmodC');
  Iterable<int> gen(int v) sync* {
    p('lib/lib/carrier.dart:20:17 gen');
    yield v;
  }
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  for (final x in gen(a)) {
    r = x;
  }
  sink(r);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:33:6 ctxXmodSE');
  Iterable<String> gen(String v) sync* {
    p('lib/lib/carrier.dart:35:20 gen');
    yield v;
  }
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  for (final x in gen(a)) {
    r = x;
  }
  sinkString(r);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:48:6 ctxXmodSC');
  Iterable<String> gen(String v) sync* {
    p('lib/lib/carrier.dart:50:20 gen');
    yield v;
  }
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  for (final x in gen(a)) {
    r = x;
  }
  sinkString(r);
}

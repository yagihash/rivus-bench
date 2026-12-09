import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  int pick(int v) {
    p('lib/lib/carrier.dart:8:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sink(r);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:16:6 ctxXmodC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  int pick(int v) {
    p('lib/lib/carrier.dart:21:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sink(r);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:29:6 ctxXmodSE');
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  String pick(String v) {
    p('lib/lib/carrier.dart:34:10 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sinkString(r);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:42:6 ctxXmodSC');
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  String pick(String v) {
    p('lib/lib/carrier.dart:47:10 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sinkString(r);
}

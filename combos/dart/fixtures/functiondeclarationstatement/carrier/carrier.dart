import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  int pick(int v) {
    p('carrier/carrier.dart:8:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sink(r);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:16:6 ctxPkgC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  int pick(int v) {
    p('carrier/carrier.dart:21:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sink(r);
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:29:6 ctxPkgSE');
  final a = ctxSrc;
  final b = "c20";
  final u = "c30";
  String pick(String v) {
    p('carrier/carrier.dart:34:10 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sinkString(r);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:42:6 ctxPkgSC');
  final a = "c10";
  final b = "c20";
  final u = ctxSrc;
  String pick(String v) {
    p('carrier/carrier.dart:47:10 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  sinkString(r);
}

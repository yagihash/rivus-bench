import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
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
  sink(r + n);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:19:6 ctxPkgC');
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
  sink(r + n);
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:35:6 ctxPkgSE');
  final u = "c40";
  final a = ctxSrc;
  final b = "c20";
  final w = "c30";
  var n = "";
  final f = (String x) {
    p('carrier/carrier.dart:42:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sinkString(r + n);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:51:6 ctxPkgSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  final w = "c30";
  var n = "";
  final f = (String x) {
    p('carrier/carrier.dart:58:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  sinkString(r + n);
}

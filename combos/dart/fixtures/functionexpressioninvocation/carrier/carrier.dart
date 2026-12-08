import 'package:rivus_bench_rt/rt.dart';

void ctxPkgE(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final f1 = (int x) {
    p('carrier/carrier.dart:8:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('carrier/carrier.dart:12:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:21:6 ctxPkgI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final f1 = (int x) {
    p('carrier/carrier.dart:26:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('carrier/carrier.dart:30:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:39:6 ctxPkgC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final f1 = (int x) {
    p('carrier/carrier.dart:44:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('carrier/carrier.dart:48:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

void ctxPkgSE(String ctxSrc) {
  p('carrier/carrier.dart:57:6 ctxPkgSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final f1 = (String x) {
    p('carrier/carrier.dart:62:14 func-lit');
    return x + "mark";
  };
  final f2 = (String x) {
    p('carrier/carrier.dart:66:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sinkString(r);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:75:6 ctxPkgSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final f1 = (String x) {
    p('carrier/carrier.dart:80:14 func-lit');
    return x + "mark";
  };
  final f2 = (String x) {
    p('carrier/carrier.dart:84:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sinkString(r);
}

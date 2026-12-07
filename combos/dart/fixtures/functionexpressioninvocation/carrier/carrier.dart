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

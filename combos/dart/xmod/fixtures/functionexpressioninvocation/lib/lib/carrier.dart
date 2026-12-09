import 'package:rivus_bench_rt/rt.dart';

void ctxXmodE(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final f1 = (int x) {
    p('lib/lib/carrier.dart:8:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('lib/lib/carrier.dart:12:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

void ctxXmodI(int ctxSrc) {
  p('lib/lib/carrier.dart:21:6 ctxXmodI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final f1 = (int x) {
    p('lib/lib/carrier.dart:26:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('lib/lib/carrier.dart:30:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:39:6 ctxXmodC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final f1 = (int x) {
    p('lib/lib/carrier.dart:44:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('lib/lib/carrier.dart:48:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

void ctxXmodSE(String ctxSrc) {
  p('lib/lib/carrier.dart:57:6 ctxXmodSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final f1 = (String x) {
    p('lib/lib/carrier.dart:62:14 func-lit');
    return x + "mark";
  };
  final f2 = (String x) {
    p('lib/lib/carrier.dart:66:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sinkString(r);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:75:6 ctxXmodSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final f1 = (String x) {
    p('lib/lib/carrier.dart:80:14 func-lit');
    return x + "mark";
  };
  final f2 = (String x) {
    p('lib/lib/carrier.dart:84:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sinkString(r);
}

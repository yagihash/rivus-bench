part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final f1 = (int x) {
    p('carrier.part.dart:8:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('carrier.part.dart:12:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:21:6 ctxFileI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final f1 = (int x) {
    p('carrier.part.dart:26:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('carrier.part.dart:30:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:39:6 ctxFileC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final f1 = (int x) {
    p('carrier.part.dart:44:14 func-lit');
    return x + -5;
  };
  final f2 = (int x) {
    p('carrier.part.dart:48:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sink(r);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:57:6 ctxFileSE');
  final c = 20;
  final u = "c30";
  final a = ctxSrc;
  final f1 = (String x) {
    p('carrier.part.dart:62:14 func-lit');
    return x + "mark";
  };
  final f2 = (String x) {
    p('carrier.part.dart:66:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sinkString(r);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:75:6 ctxFileSC');
  final c = 20;
  final u = ctxSrc;
  final a = "c10";
  final f1 = (String x) {
    p('carrier.part.dart:80:14 func-lit');
    return x + "mark";
  };
  final f2 = (String x) {
    p('carrier.part.dart:84:14 func-lit');
    return x;
  };
  final g = c >= 0 && d() ? f1 : f2;
  final r = (g)(a);
  sinkString(r);
}

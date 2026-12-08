part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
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
  return r;
}

int ctxFileI(int ctxSrc) {
  p('carrier.part.dart:21:5 ctxFileI');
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
  return r;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:39:5 ctxFileC');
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
  return r;
}

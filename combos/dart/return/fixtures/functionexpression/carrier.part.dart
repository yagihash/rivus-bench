part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('carrier.part.dart:10:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  return r + n;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:19:5 ctxFileC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final w = 30;
  var n = 0;
  final f = (int x) {
    p('carrier.part.dart:26:13 func-lit');
    n = w;
    return x + a;
  };
  final r = f(b);
  return r + n;
}

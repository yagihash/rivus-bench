part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  int pick(int v) {
    p('carrier.part.dart:8:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  return r;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:16:5 ctxFileC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  int pick(int v) {
    p('carrier.part.dart:21:7 pick');
    return d() ? v : a;
  }
  final r = pick(b);
  return r;
}

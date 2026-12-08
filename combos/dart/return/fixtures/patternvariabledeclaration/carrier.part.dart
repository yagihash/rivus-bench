part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  final a = 10;
  final b = ctxSrc;
  var (c, e) = (a, b);
  final u = 30;
  return e;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:12:5 ctxFileC');
  final a = 10;
  final b = 20;
  var (c, e) = (a, b);
  final u = ctxSrc;
  return e;
}

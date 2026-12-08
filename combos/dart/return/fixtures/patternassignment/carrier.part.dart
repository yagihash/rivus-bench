part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  var a = 10;
  var b = ctxSrc;
  final u = 30;
  (a, b) = (b, a);
  return a;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:12:5 ctxFileC');
  var a = 10;
  var b = 20;
  final u = ctxSrc;
  (a, b) = (b, a);
  return a;
}

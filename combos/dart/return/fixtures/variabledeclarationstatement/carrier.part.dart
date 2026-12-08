part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  final u = 20;
  var x = ctxSrc, y = x;
  return y;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:10:5 ctxFileC');
  final u = ctxSrc;
  var x = 10, y = x;
  return y;
}

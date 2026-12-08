part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  final u = 30;
  var x = ctxSrc, y = x + 20;
  return y;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:10:5 ctxFileC');
  final u = ctxSrc;
  var x = 10, y = x + 20;
  return y;
}

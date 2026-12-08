part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  final u = 30;
  var x = ctxSrc;
  x >>>= (20 & 7);
  return x;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:11:5 ctxFileC');
  final u = ctxSrc;
  var x = 10;
  x >>>= (20 & 7);
  return x;
}

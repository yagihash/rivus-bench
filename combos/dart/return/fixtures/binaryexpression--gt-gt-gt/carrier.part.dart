part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  final u = 30;
  final x = ctxSrc >>> (20 & 7);
  return x;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:10:5 ctxFileC');
  final u = ctxSrc;
  final x = 10 >>> (20 & 7);
  return x;
}

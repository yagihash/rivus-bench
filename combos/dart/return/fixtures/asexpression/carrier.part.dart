part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  final u = 20;
  final Object o = ctxSrc;
  final x = o as int;
  return x;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:11:5 ctxFileC');
  final u = ctxSrc;
  final Object o = 10;
  final x = o as int;
  return x;
}

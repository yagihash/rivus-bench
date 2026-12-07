part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final u = 20;
  final Object o = ctxSrc;
  final x = o as int;
  sink(x);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:11:6 ctxFileC');
  final u = ctxSrc;
  final Object o = 10;
  final x = o as int;
  sink(x);
}

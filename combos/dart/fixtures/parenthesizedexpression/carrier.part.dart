part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final u = 20;
  final x = (ctxSrc);
  sink(x);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:10:6 ctxFileC');
  final u = ctxSrc;
  final x = (10);
  sink(x);
}

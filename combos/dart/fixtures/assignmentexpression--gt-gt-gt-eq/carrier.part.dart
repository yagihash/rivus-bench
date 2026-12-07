part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final u = 30;
  var x = ctxSrc;
  x >>>= (20 & 7);
  sink(x);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:11:6 ctxFileC');
  final u = ctxSrc;
  var x = 10;
  x >>>= (20 & 7);
  sink(x);
}

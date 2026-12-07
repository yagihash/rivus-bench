part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  var a = 10;
  var b = ctxSrc;
  final u = 30;
  (a, b) = (b, a);
  sink(a);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:12:6 ctxFileC');
  var a = 10;
  var b = 20;
  final u = ctxSrc;
  (a, b) = (b, a);
  sink(a);
}

part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  var x = ctxSrc, y = 20;
  sink(x);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:9:6 ctxFileC');
  var x = 10, y = ctxSrc;
  sink(x);
}

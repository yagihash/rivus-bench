part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  var x = ctxSrc, y = 20;
  return x;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:9:5 ctxFileC');
  var x = 10, y = ctxSrc;
  return x;
}

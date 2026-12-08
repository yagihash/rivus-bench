part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  var x = ctxSrc;
  {
    final x = 20;
    final y = x;
  }
  return x;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:13:5 ctxFileC');
  var x = 10;
  {
    final x = ctxSrc;
    final y = x;
  }
  return x;
}

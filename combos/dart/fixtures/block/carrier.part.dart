part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  var x = ctxSrc;
  {
    final x = 20;
    final y = x;
  }
  sink(x);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:13:6 ctxFileC');
  var x = 10;
  {
    final x = ctxSrc;
    final y = x;
  }
  sink(x);
}

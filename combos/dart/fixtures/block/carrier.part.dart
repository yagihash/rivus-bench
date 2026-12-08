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

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:23:6 ctxFileSE');
  var x = ctxSrc;
  {
    final x = "c20";
    final y = x;
  }
  sinkString(x);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:33:6 ctxFileSC');
  var x = "c10";
  {
    final x = ctxSrc;
    final y = x;
  }
  sinkString(x);
}

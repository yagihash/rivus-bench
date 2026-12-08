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

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:15:6 ctxFileSE');
  var x = ctxSrc, y = "c20";
  sinkString(x);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:21:6 ctxFileSC');
  var x = "c10", y = ctxSrc;
  sinkString(x);
}

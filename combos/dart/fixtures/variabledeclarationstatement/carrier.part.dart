part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final u = 20;
  var x = ctxSrc, y = x;
  sink(y);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:10:6 ctxFileC');
  final u = ctxSrc;
  var x = 10, y = x;
  sink(y);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:17:6 ctxFileSE');
  final u = "c20";
  var x = ctxSrc, y = x;
  sinkString(y);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:24:6 ctxFileSC');
  final u = ctxSrc;
  var x = "c10", y = x;
  sinkString(y);
}

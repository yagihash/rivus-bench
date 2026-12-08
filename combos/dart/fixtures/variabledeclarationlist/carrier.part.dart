part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final u = 30;
  var x = ctxSrc, y = x + 20;
  sink(y);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:10:6 ctxFileC');
  final u = ctxSrc;
  var x = 10, y = x + 20;
  sink(y);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:17:6 ctxFileSE');
  final u = "c30";
  var x = ctxSrc, y = x + "c20";
  sinkString(y);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:24:6 ctxFileSC');
  final u = ctxSrc;
  var x = "c10", y = x + "c20";
  sinkString(y);
}

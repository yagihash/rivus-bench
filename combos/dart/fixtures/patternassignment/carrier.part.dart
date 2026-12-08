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

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:21:6 ctxFileSE');
  var a = "c10";
  var b = ctxSrc;
  final u = "c30";
  (a, b) = (b, a);
  sinkString(a);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:30:6 ctxFileSC');
  var a = "c10";
  var b = "c20";
  final u = ctxSrc;
  (a, b) = (b, a);
  sinkString(a);
}

part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final u = 30;
  var x = ctxSrc;
  x += 20;
  sink(x);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:11:6 ctxFileC');
  final u = ctxSrc;
  var x = 10;
  x += 20;
  sink(x);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:19:6 ctxFileSE');
  final u = "c30";
  var x = ctxSrc;
  x += "c20";
  sinkString(x);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:27:6 ctxFileSC');
  final u = ctxSrc;
  var x = "c10";
  x += "c20";
  sinkString(x);
}

part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final u = 30;
  final a = 10;
  final b = ctxSrc;
  var x = a;
  x = b;
  sink(x);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:13:6 ctxFileC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  var x = a;
  x = b;
  sink(x);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:23:6 ctxFileSE');
  final u = "c30";
  final a = "c10";
  final b = ctxSrc;
  var x = a;
  x = b;
  sinkString(x);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:33:6 ctxFileSC');
  final u = ctxSrc;
  final a = "c10";
  final b = "c20";
  var x = a;
  x = b;
  sinkString(x);
}

part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final u = 20;
  final Object o = ctxSrc;
  final x = o as int;
  sink(x);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:11:6 ctxFileC');
  final u = ctxSrc;
  final Object o = 10;
  final x = o as int;
  sink(x);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:19:6 ctxFileSE');
  final u = "c20";
  final Object o = ctxSrc;
  final x = o as String;
  sinkString(x);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:27:6 ctxFileSC');
  final u = ctxSrc;
  final Object o = "c10";
  final x = o as String;
  sinkString(x);
}

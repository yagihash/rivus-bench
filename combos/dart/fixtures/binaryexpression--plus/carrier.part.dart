part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final u = 30;
  final x = ctxSrc + 20;
  sink(x);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:10:6 ctxFileC');
  final u = ctxSrc;
  final x = 10 + 20;
  sink(x);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:17:6 ctxFileSE');
  final u = "c30";
  final x = ctxSrc + "c20";
  sinkString(x);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:24:6 ctxFileSC');
  final u = ctxSrc;
  final x = "c10" + "c20";
  sinkString(x);
}

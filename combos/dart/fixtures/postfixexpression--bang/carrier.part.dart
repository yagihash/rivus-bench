part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final u = 20;
  final int? n = ctxSrc;
  final x = n!;
  sink(x);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:11:6 ctxFileC');
  final u = ctxSrc;
  final int? n = 10;
  final x = n!;
  sink(x);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:19:6 ctxFileSE');
  final u = "c20";
  final String? n = ctxSrc;
  final x = n!;
  sinkString(x);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:27:6 ctxFileSC');
  final u = ctxSrc;
  final String? n = "c10";
  final x = n!;
  sinkString(x);
}

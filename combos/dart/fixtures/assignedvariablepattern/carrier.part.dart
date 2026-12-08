part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  int a = 10;
  int b = ctxSrc;
  final u = 30;
  [a, b] = [b, a];
  sink(a);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:12:6 ctxFileC');
  int a = 10;
  int b = 20;
  final u = ctxSrc;
  [a, b] = [b, a];
  sink(a);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:21:6 ctxFileSE');
  String a = "c10";
  String b = ctxSrc;
  final u = "c30";
  [a, b] = [b, a];
  sinkString(a);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:30:6 ctxFileSC');
  String a = "c10";
  String b = "c20";
  final u = ctxSrc;
  [a, b] = [b, a];
  sinkString(a);
}

part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final Object o = ctxSrc;
  final u = 20;
  if (o case int n) {
    sink(n);
  }
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:12:6 ctxFileC');
  final Object o = 10;
  final u = ctxSrc;
  if (o case int n) {
    sink(n);
  }
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:21:6 ctxFileSE');
  final Object o = ctxSrc;
  final u = "c20";
  if (o case String n) {
    sinkString(n);
  }
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:30:6 ctxFileSC');
  final Object o = "c10";
  final u = ctxSrc;
  if (o case String n) {
    sinkString(n);
  }
}

part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  int x;
  final c = 30;
  final u = 40;
  if (c >= 0 && d()) {
    x = ctxSrc;
  } else {
    x = 20;
  }
  sink(x);
}

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:16:6 ctxFileI');
  int x;
  final c = ctxSrc;
  final u = 40;
  if (c >= 0 && d()) {
    x = 10;
  } else {
    x = 20;
  }
  sink(x);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:29:6 ctxFileC');
  int x;
  final c = 30;
  final u = ctxSrc;
  if (c >= 0 && d()) {
    x = 10;
  } else {
    x = 20;
  }
  sink(x);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:42:6 ctxFileSE');
  String x;
  final c = 30;
  final u = "c40";
  if (c >= 0 && d()) {
    x = ctxSrc;
  } else {
    x = "c20";
  }
  sinkString(x);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:55:6 ctxFileSC');
  String x;
  final c = 30;
  final u = ctxSrc;
  if (c >= 0 && d()) {
    x = "c10";
  } else {
    x = "c20";
  }
  sinkString(x);
}

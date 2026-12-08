part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  var x = 10;
  final c = 30;
  final u = 40;
  if (c >= 0 && d()) {
    x = ctxSrc;
  }
  sink(x);
}

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:14:6 ctxFileI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  if (c >= 0 && d()) {
    x = 20;
  }
  sink(x);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:25:6 ctxFileC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  if (c >= 0 && d()) {
    x = 20;
  }
  sink(x);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:36:6 ctxFileSE');
  var x = "c10";
  final c = 30;
  final u = "c40";
  if (c >= 0 && d()) {
    x = ctxSrc;
  }
  sinkString(x);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:47:6 ctxFileSC');
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  if (c >= 0 && d()) {
    x = "c20";
  }
  sinkString(x);
}

part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  var x = 10;
  final c = 30;
  final u = 40;
  var n = 0;
  while (n < 2 && c >= 0 && d()) {
    x = ctxSrc;
    n++;
  }
  sink(x);
}

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:16:6 ctxFileI');
  var x = 10;
  final c = ctxSrc;
  final u = 40;
  var n = 0;
  while (n < 2 && c >= 0 && d()) {
    x = 20;
    n++;
  }
  sink(x);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:29:6 ctxFileC');
  var x = 10;
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  while (n < 2 && c >= 0 && d()) {
    x = 20;
    n++;
  }
  sink(x);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:42:6 ctxFileSE');
  var x = "c10";
  final c = 30;
  final u = "c40";
  var n = 0;
  while (n < 2 && c >= 0 && d()) {
    x = ctxSrc;
    n++;
  }
  sinkString(x);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:55:6 ctxFileSC');
  var x = "c10";
  final c = 30;
  final u = ctxSrc;
  var n = 0;
  while (n < 2 && c >= 0 && d()) {
    x = "c20";
    n++;
  }
  sinkString(x);
}

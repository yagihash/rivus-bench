part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final a = ctxSrc;
  var x = 20;
  final c = 30;
  final u = 40;
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sink(x);
}

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:15:6 ctxFileI');
  final a = 10;
  var x = 20;
  final c = ctxSrc;
  final u = 40;
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sink(x);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:27:6 ctxFileC');
  final a = 10;
  var x = 20;
  final c = 30;
  final u = ctxSrc;
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sink(x);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:39:6 ctxFileSE');
  final a = ctxSrc;
  var x = "c20";
  final c = 30;
  final u = "c40";
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sinkString(x);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:51:6 ctxFileSC');
  final a = "c10";
  var x = "c20";
  final c = 30;
  final u = ctxSrc;
  if (a case final n when c >= 0 && d()) {
    x = n;
  }
  sinkString(x);
}

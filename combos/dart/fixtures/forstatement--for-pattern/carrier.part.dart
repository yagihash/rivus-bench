part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  var x = 30;
  final a = ctxSrc;
  final b = 20;
  final c = 40;
  final u = 50;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:17:6 ctxFileI');
  var x = 30;
  final a = 10;
  final b = 20;
  final c = ctxSrc;
  final u = 50;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:31:6 ctxFileC');
  var x = 30;
  final a = 10;
  final b = 20;
  final c = 40;
  final u = ctxSrc;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:45:6 ctxFileSE');
  var x = "c30";
  final a = ctxSrc;
  final b = "c20";
  final c = 40;
  final u = "c50";
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sinkString(x);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:59:6 ctxFileSC');
  var x = "c30";
  final a = "c10";
  final b = "c20";
  final c = 40;
  final u = ctxSrc;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sinkString(x);
}

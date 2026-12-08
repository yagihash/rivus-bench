part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  int n;
  var x = 20;
  final c = 30;
  final u = 40;
  for (n = ctxSrc; c >= 0 && d(); ) {
    x = n;
    break;
  }
  sink(x);
}

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:16:6 ctxFileI');
  int n;
  var x = 20;
  final c = ctxSrc;
  final u = 40;
  for (n = 10; c >= 0 && d(); ) {
    x = n;
    break;
  }
  sink(x);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:29:6 ctxFileC');
  int n;
  var x = 20;
  final c = 30;
  final u = ctxSrc;
  for (n = 10; c >= 0 && d(); ) {
    x = n;
    break;
  }
  sink(x);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:42:6 ctxFileSE');
  String n;
  var x = "c20";
  final c = 30;
  final u = "c40";
  for (n = ctxSrc; c >= 0 && d(); ) {
    x = n;
    break;
  }
  sinkString(x);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:55:6 ctxFileSC');
  String n;
  var x = "c20";
  final c = 30;
  final u = ctxSrc;
  for (n = "c10"; c >= 0 && d(); ) {
    x = n;
    break;
  }
  sinkString(x);
}

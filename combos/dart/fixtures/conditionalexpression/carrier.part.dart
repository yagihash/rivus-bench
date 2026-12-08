part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final c = 30;
  final u = 40;
  final x = (c >= 0 && d()) ? ctxSrc : 20;
  sink(x);
}

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:11:6 ctxFileI');
  final c = ctxSrc;
  final u = 40;
  final x = (c >= 0 && d()) ? 10 : 20;
  sink(x);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:19:6 ctxFileC');
  final c = 30;
  final u = ctxSrc;
  final x = (c >= 0 && d()) ? 10 : 20;
  sink(x);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:27:6 ctxFileSE');
  final c = 30;
  final u = "c40";
  final x = (c >= 0 && d()) ? ctxSrc : "c20";
  sinkString(x);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:35:6 ctxFileSC');
  final c = 30;
  final u = ctxSrc;
  final x = (c >= 0 && d()) ? "c10" : "c20";
  sinkString(x);
}

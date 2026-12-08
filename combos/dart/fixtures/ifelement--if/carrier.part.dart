part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final c = 30;
  final u = 40;
  final l = [10, if (c >= 0 && d()) ctxSrc];
  sink(l.last);
}

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:11:6 ctxFileI');
  final c = ctxSrc;
  final u = 40;
  final l = [10, if (c >= 0 && d()) 20];
  sink(l.last);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:19:6 ctxFileC');
  final c = 30;
  final u = ctxSrc;
  final l = [10, if (c >= 0 && d()) 20];
  sink(l.last);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:27:6 ctxFileSE');
  final c = 30;
  final u = "c40";
  final l = ["c10", if (c >= 0 && d()) ctxSrc];
  sinkString(l.last);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:35:6 ctxFileSC');
  final c = 30;
  final u = ctxSrc;
  final l = ["c10", if (c >= 0 && d()) "c20"];
  sinkString(l.last);
}

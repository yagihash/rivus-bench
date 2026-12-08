part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final l = [(10, ctxSrc)];
  final u = 30;
  for (var (a, b) in l) {
    sink(b);
  }
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:12:6 ctxFileC');
  final l = [(10, 20)];
  final u = ctxSrc;
  for (var (a, b) in l) {
    sink(b);
  }
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:21:6 ctxFileSE');
  final l = [("c10", ctxSrc)];
  final u = "c30";
  for (var (a, b) in l) {
    sinkString(b);
  }
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:30:6 ctxFileSC');
  final l = [("c10", "c20")];
  final u = ctxSrc;
  for (var (a, b) in l) {
    sinkString(b);
  }
}

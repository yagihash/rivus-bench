part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final l = [10, ctxSrc];
  final u = 30;
  if (l case [_, ...var rest]) {
    sink(rest[0]);
  }
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:12:6 ctxFileC');
  final l = [10, 20];
  final u = ctxSrc;
  if (l case [_, ...var rest]) {
    sink(rest[0]);
  }
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:21:6 ctxFileSE');
  final l = ["c10", ctxSrc];
  final u = "c30";
  if (l case [_, ...var rest]) {
    sinkString(rest[0]);
  }
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:30:6 ctxFileSC');
  final l = ["c10", "c20"];
  final u = ctxSrc;
  if (l case [_, ...var rest]) {
    sinkString(rest[0]);
  }
}

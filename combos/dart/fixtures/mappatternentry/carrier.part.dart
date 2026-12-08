part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final m = {1: 10, 2: ctxSrc};
  final u = 30;
  if (m case {2: var v}) {
    sink(v);
  }
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:12:6 ctxFileC');
  final m = {1: 10, 2: 20};
  final u = ctxSrc;
  if (m case {2: var v}) {
    sink(v);
  }
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:21:6 ctxFileSE');
  final m = {1: "c10", 2: ctxSrc};
  final u = "c30";
  if (m case {2: var v}) {
    sinkString(v);
  }
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:30:6 ctxFileSC');
  final m = {1: "c10", 2: "c20"};
  final u = ctxSrc;
  if (m case {2: var v}) {
    sinkString(v);
  }
}

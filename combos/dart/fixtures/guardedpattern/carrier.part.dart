part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final int o = ctxSrc;
  final u = 20;
  switch (o) {
    case var x when d():
      sink(x);
    default:
      break;
  }
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:15:6 ctxFileC');
  final int o = 10;
  final u = ctxSrc;
  switch (o) {
    case var x when d():
      sink(x);
    default:
      break;
  }
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:27:6 ctxFileSE');
  final String o = ctxSrc;
  final u = "c20";
  switch (o) {
    case var x when d():
      sinkString(x);
    default:
      break;
  }
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:39:6 ctxFileSC');
  final String o = "c10";
  final u = ctxSrc;
  switch (o) {
    case var x when d():
      sinkString(x);
    default:
      break;
  }
}

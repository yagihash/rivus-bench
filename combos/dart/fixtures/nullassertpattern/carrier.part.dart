part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final int? o = ctxSrc;
  final u = 20;
  if (o case var x!) {
    sink(x);
  }
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:12:6 ctxFileC');
  final int? o = 10;
  final u = ctxSrc;
  if (o case var x!) {
    sink(x);
  }
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:21:6 ctxFileSE');
  final String? o = ctxSrc;
  final u = "c20";
  if (o case var x!) {
    sinkString(x);
  }
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:30:6 ctxFileSC');
  final String? o = "c10";
  final u = ctxSrc;
  if (o case var x!) {
    sinkString(x);
  }
}

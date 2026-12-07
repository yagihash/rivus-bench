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

part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final a = ctxSrc;
  final u = 20;
  final r = giveflow_arrow_body_result__file(a);
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:11:6 ctxFileC');
  final a = 10;
  final u = ctxSrc;
  final r = givectrl_1__file(a);
  sink(r);
}

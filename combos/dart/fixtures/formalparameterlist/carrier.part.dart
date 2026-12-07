part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r = mixflow_list_positional__file(a, q: b);
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:12:6 ctxFileC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r = mixctrl_1__file(a, q: b);
  sink(r);
}

part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final r1 = growflow_default_kept_arg__file(a);
  final r2 = growflow_default_kept_arg__file(-5, b);
  final r = r1 + r2;
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:14:6 ctxFileC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final r1 = growctrl_1__file(a);
  final r2 = growctrl_1__file(-5, b);
  final r = r1 + r2;
  sink(r);
}

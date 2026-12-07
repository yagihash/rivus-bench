part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final a = ctxSrc;
  final u = 20;
  final h = ABflow_alias_mixin_super_arg__file();
  final r = h.pass(a);
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:12:6 ctxFileC');
  final a = 10;
  final u = ctxSrc;
  final h = ABctrl_1__file();
  final r = h.pass(a);
  sink(r);
}

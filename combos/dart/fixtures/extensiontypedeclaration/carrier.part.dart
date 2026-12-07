part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final a = ctxSrc;
  final u = 20;
  final m = Mtflow_extension_type_arg__file(a);
  final r = m.doubled();
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:12:6 ctxFileC');
  final a = 10;
  final u = ctxSrc;
  final m = Mtctrl_1__file(a);
  final r = m.doubled();
  sink(r);
}

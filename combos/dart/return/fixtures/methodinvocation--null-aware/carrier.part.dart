part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  final c = 20;
  final u = 30;
  final a = ctxSrc;
  final base = Fxflow_null_aware_arg__file();
  final Fxflow_null_aware_arg__file? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return r ?? 0;
}

int ctxFileI(int ctxSrc) {
  p('carrier.part.dart:14:5 ctxFileI');
  final c = ctxSrc;
  final u = 30;
  final a = 10;
  final base = Fxflow_null_aware_cond__file();
  final Fxflow_null_aware_cond__file? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return r ?? 0;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:25:5 ctxFileC');
  final c = 20;
  final u = ctxSrc;
  final a = 10;
  final base = Fxctrl_1__file();
  final Fxctrl_1__file? o = c >= 0 && d() ? base : null;
  final r = o?.m(a);
  return r ?? 0;
}

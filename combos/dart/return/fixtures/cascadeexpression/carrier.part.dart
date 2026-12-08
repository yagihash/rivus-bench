part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  final c = 40;
  final u = 50;
  final a = ctxSrc;
  final b = 20;
  final w = 30;
  final o = Fxflow_section_field__file()
    ..f = a
    ..v = b;
  final Fxflow_section_field__file? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  return r;
}

int ctxFileI(int ctxSrc) {
  p('carrier.part.dart:19:5 ctxFileI');
  final c = ctxSrc;
  final u = 50;
  final a = 10;
  final b = 20;
  final w = 30;
  final o = Fxflow_null_aware_cond__file()
    ..f = a
    ..v = b;
  final Fxflow_null_aware_cond__file? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  return r;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:35:5 ctxFileC');
  final c = 40;
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final w = 30;
  final o = Fxctrl_1__file()
    ..f = a
    ..v = b;
  final Fxctrl_1__file? n = c >= 0 && d() ? o : null;
  n?..put(w);
  final r = o.f + o.v + o.h;
  return r;
}

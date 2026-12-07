part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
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
  sink(r);
}

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:19:6 ctxFileI');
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
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:35:6 ctxFileC');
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
  sink(r);
}

part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  final u = 40;
  final a = ctxSrc;
  final b = 20;
  final c = 30;
  final o = Fxflow_prefixed_field__file();
  o.f = a;
  o.v = b;
  Fxflow_prefixed_field__file.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxflow_prefixed_field__file.s;
  return x + y + z;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:19:5 ctxFileC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final c = 30;
  final o = Fxctrl_1__file();
  o.f = a;
  o.v = b;
  Fxctrl_1__file.s = c;
  final x = o.f;
  final y = o.v;
  final z = Fxctrl_1__file.s;
  return x + y + z;
}

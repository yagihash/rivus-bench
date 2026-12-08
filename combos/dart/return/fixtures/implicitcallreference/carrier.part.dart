part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  final u = 20;
  final a = ctxSrc;
  final o = Fxflow_call_through_ref__file();
  final int Function(int) f = o;
  final r = f(a);
  return r;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:13:5 ctxFileC');
  final u = ctxSrc;
  final a = 10;
  final o = Fxctrl_1__file();
  final int Function(int) f = o;
  final r = f(a);
  return r;
}

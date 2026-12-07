part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final a = ctxSrc;
  final u = 20;
  final o = Stflow_setter_arg_field__file();
  o.s = a;
  final r = o.s;
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:13:6 ctxFileC');
  final a = 10;
  final u = ctxSrc;
  final o = Stctrl_1__file();
  o.s = a;
  final r = o.s;
  sink(r);
}

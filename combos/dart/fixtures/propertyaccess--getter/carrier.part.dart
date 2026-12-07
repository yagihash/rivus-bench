part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final u = 30;
  final a = ctxSrc;
  final b = 20;
  final x = Gxflow_getter_field__file(a).v;
  final y = Gxflow_getter_field__file(b).w;
  sink(x + y);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:13:6 ctxFileC');
  final u = ctxSrc;
  final a = 10;
  final b = 20;
  final x = Gxctrl_1__file(a).v;
  final y = Gxctrl_1__file(b).w;
  sink(x + y);
}

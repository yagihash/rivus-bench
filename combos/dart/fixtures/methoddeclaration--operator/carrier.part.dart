part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final a = ctxSrc;
  final b = 20;
  final u = 30;
  final o = Opflow_operator_receiver_field__file();
  o.n = a;
  final r = o + b;
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:14:6 ctxFileC');
  final a = 10;
  final b = 20;
  final u = ctxSrc;
  final o = Opctrl_1__file();
  o.n = a;
  final r = o + b;
  sink(r);
}

part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final a = ctxSrc;
  final u = 30;
  var b = Cpflow_operator_arg__file();
  b.v = 20;
  b += a;
  final r = b.v;
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:14:6 ctxFileC');
  final a = 10;
  final u = ctxSrc;
  var b = Cpctrl_1__file();
  b.v = 20;
  b += a;
  final r = b.v;
  sink(r);
}

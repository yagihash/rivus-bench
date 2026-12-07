part of 'fixture.dart';

void ctxFileI(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileI');
  final a = 10;
  final b = ctxSrc;
  final pr = Pairflow_patfield_second__file(a, b);
  final u = 30;
  if (pr case Pairflow_patfield_second__file(second: var v)) {
    sink(v);
  }
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:14:6 ctxFileC');
  final a = 10;
  final b = 20;
  final pr = Pairctrl_1__file(a, b);
  final u = ctxSrc;
  if (pr case Pairctrl_1__file(second: var v)) {
    sink(v);
  }
}

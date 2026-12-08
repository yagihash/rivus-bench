part of 'fixture.dart';

int ctxFileI(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileI');
  var ctxRes = 0;
  final a = 10;
  final b = ctxSrc;
  final pr = Pairflow_patfield_second__file(a, b);
  final u = 30;
  if (pr case Pairflow_patfield_second__file(second: var v)) {
    ctxRes = v;
  }
  return ctxRes;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:16:5 ctxFileC');
  var ctxRes = 0;
  final a = 10;
  final b = 20;
  final pr = Pairctrl_1__file(a, b);
  final u = ctxSrc;
  if (pr case Pairctrl_1__file(second: var v)) {
    ctxRes = v;
  }
  return ctxRes;
}

part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  var ctxRes = 0;
  final int o = ctxSrc;
  final u = 20;
  switch (o) {
    case var x when d():
      ctxRes = x;
    default:
      break;
  }
  return ctxRes;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:17:5 ctxFileC');
  var ctxRes = 0;
  final int o = 10;
  final u = ctxSrc;
  switch (o) {
    case var x when d():
      ctxRes = x;
    default:
      break;
  }
  return ctxRes;
}

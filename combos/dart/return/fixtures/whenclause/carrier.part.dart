part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = 40;
  switch (o) {
    case var x when x >= 0:
      r = ctxSrc;
    default:
      break;
  }
  return r;
}

int ctxFileI(int ctxSrc) {
  p('carrier.part.dart:17:5 ctxFileI');
  final int o = d() ? ctxSrc : -1;
  var r = 10;
  final u = 40;
  switch (o) {
    case var x when x >= 0:
      r = 20;
    default:
      break;
  }
  return r;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:31:5 ctxFileC');
  final int o = d() ? 30 : -1;
  var r = 10;
  final u = ctxSrc;
  switch (o) {
    case var x when x >= 0:
      r = 20;
    default:
      break;
  }
  return r;
}

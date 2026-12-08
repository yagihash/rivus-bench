part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  var ctxRes = 0;
  final Object o = ctxSrc;
  final u = 20;
  if (o case var x as int) {
    ctxRes = x;
  }
  return ctxRes;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:14:5 ctxFileC');
  var ctxRes = 0;
  final Object o = 10;
  final u = ctxSrc;
  if (o case var x as int) {
    ctxRes = x;
  }
  return ctxRes;
}

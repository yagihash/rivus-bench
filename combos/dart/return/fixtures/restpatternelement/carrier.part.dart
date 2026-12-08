part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  var ctxRes = 0;
  final l = [10, ctxSrc];
  final u = 30;
  if (l case [_, ...var rest]) {
    ctxRes = rest[0];
  }
  return ctxRes;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:14:5 ctxFileC');
  var ctxRes = 0;
  final l = [10, 20];
  final u = ctxSrc;
  if (l case [_, ...var rest]) {
    ctxRes = rest[0];
  }
  return ctxRes;
}

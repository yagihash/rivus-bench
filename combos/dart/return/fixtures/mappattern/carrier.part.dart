part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  var ctxRes = 0;
  final m = {1: 10, 2: ctxSrc};
  final u = 30;
  if (m case {2: var v}) {
    ctxRes = v;
  }
  return ctxRes;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:14:5 ctxFileC');
  var ctxRes = 0;
  final m = {1: 10, 2: 20};
  final u = ctxSrc;
  if (m case {2: var v}) {
    ctxRes = v;
  }
  return ctxRes;
}

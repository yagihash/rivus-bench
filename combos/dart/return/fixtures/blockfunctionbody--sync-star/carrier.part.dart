part of 'fixture.dart';

int ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:5 ctxFileE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  final Iterable<int> ctxIt = giveflow_sync_star_yield__file(a);
  for (final x in ctxIt) {
    r = x;
  }
  return r;
}

int ctxFileC(int ctxSrc) {
  p('carrier.part.dart:15:5 ctxFileC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  final Iterable<int> ctxIt = givectrl_1__file(a);
  for (final x in ctxIt) {
    r = x;
  }
  return r;
}

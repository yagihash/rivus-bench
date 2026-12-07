part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  for (final x in giveflow_sync_star_yield__file(a)) {
    r = x;
  }
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:14:6 ctxFileC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  for (final x in givectrl_1__file(a)) {
    r = x;
  }
  sink(r);
}

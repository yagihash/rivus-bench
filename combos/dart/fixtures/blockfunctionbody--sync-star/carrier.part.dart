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

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:25:6 ctxFileSE');
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  for (final x in giveflow_sync_star_yield_string__file(a)) {
    r = x;
  }
  sinkString(r);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:36:6 ctxFileSC');
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  for (final x in givectrl_2__file(a)) {
    r = x;
  }
  sinkString(r);
}

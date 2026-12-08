part of 'fixture.dart';

void ctxFileE(int ctxSrc) {
  p('carrier.part.dart:3:6 ctxFileE');
  final a = ctxSrc;
  final u = 20;
  final c = Cellflow_this_field_chain__file();
  final d1 = c.put(a);
  final r = d1.v;
  sink(r);
}

void ctxFileC(int ctxSrc) {
  p('carrier.part.dart:13:6 ctxFileC');
  final a = 10;
  final u = ctxSrc;
  final c = Cellctrl_1__file();
  final d1 = c.put(a);
  final r = d1.v;
  sink(r);
}

void ctxFileSE(String ctxSrc) {
  p('carrier.part.dart:23:6 ctxFileSE');
  final a = ctxSrc;
  final u = "c20";
  final c = Cellflow_this_field_chain_string__file();
  final d1 = c.put(a);
  final r = d1.v;
  sinkString(r);
}

void ctxFileSC(String ctxSrc) {
  p('carrier.part.dart:33:6 ctxFileSC');
  final a = "c10";
  final u = ctxSrc;
  final c = Cellctrl_2__file();
  final d1 = c.put(a);
  final r = d1.v;
  sinkString(r);
}

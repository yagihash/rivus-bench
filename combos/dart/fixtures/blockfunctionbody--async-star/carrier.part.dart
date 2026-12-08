part of 'fixture.dart';

Future<void> ctxFileE(int ctxSrc) async {
  p('carrier.part.dart:3:14 ctxFileE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  await for (final x in giveflow_async_star_yield__file(a)) {
    r = x;
  }
  sink(r);
}

Future<void> ctxFileC(int ctxSrc) async {
  p('carrier.part.dart:14:14 ctxFileC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  await for (final x in givectrl_1__file(a)) {
    r = x;
  }
  sink(r);
}

Future<void> ctxFileSE(String ctxSrc) async {
  p('carrier.part.dart:25:14 ctxFileSE');
  final a = ctxSrc;
  final u = "c20";
  var r = "";
  await for (final x in giveflow_async_star_yield_string__file(a)) {
    r = x;
  }
  sinkString(r);
}

Future<void> ctxFileSC(String ctxSrc) async {
  p('carrier.part.dart:36:14 ctxFileSC');
  final a = "c10";
  final u = ctxSrc;
  var r = "";
  await for (final x in givectrl_2__file(a)) {
    r = x;
  }
  sinkString(r);
}

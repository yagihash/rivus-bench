part of 'fixture.dart';

Future<void> ctxFileE(int ctxSrc) async {
  p('carrier.part.dart:3:14 ctxFileE');
  final u = 20;
  final a = ctxSrc;
  final l = [await for (final x in genvflow_await_for_elem__file(a)) x];
  sink(l[0]);
}

Future<void> ctxFileC(int ctxSrc) async {
  p('carrier.part.dart:11:14 ctxFileC');
  final u = ctxSrc;
  final a = 10;
  final l = [await for (final x in genvctrl_1__file(a)) x];
  sink(l[0]);
}

Future<void> ctxFileSE(String ctxSrc) async {
  p('carrier.part.dart:19:14 ctxFileSE');
  final u = "c20";
  final a = ctxSrc;
  final l = [await for (final x in genvflow_await_for_elem_string__file(a)) x];
  sinkString(l[0]);
}

Future<void> ctxFileSC(String ctxSrc) async {
  p('carrier.part.dart:27:14 ctxFileSC');
  final u = ctxSrc;
  final a = "c10";
  final l = [await for (final x in genvctrl_2__file(a)) x];
  sinkString(l[0]);
}

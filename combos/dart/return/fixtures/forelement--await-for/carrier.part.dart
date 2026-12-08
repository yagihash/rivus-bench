part of 'fixture.dart';

Future<int> ctxFileE(int ctxSrc) async {
  p('carrier.part.dart:3:13 ctxFileE');
  final u = 20;
  final a = ctxSrc;
  final l = [await for (final x in genvflow_await_for_elem__file(a)) x];
  return l[0];
}

Future<int> ctxFileC(int ctxSrc) async {
  p('carrier.part.dart:11:13 ctxFileC');
  final u = ctxSrc;
  final a = 10;
  final l = [await for (final x in genvctrl_1__file(a)) x];
  return l[0];
}

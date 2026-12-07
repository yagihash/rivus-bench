part of 'fixture.dart';

Future<void> ctxFileE(int ctxSrc) async {
  p('carrier.part.dart:3:14 ctxFileE');
  final a = ctxSrc;
  final u = 20;
  final r = await giveflow_async_return__file(a);
  sink(r);
}

Future<void> ctxFileC(int ctxSrc) async {
  p('carrier.part.dart:11:14 ctxFileC');
  final a = 10;
  final u = ctxSrc;
  final r = await givectrl_1__file(a);
  sink(r);
}

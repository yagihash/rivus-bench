part of 'fixture.dart';

Future<int> ctxFileE(int ctxSrc) async {
  p('carrier.part.dart:3:13 ctxFileE');
  final a = ctxSrc;
  final u = 20;
  final r = await giveflow_async_return__file(a);
  return r;
}

Future<int> ctxFileC(int ctxSrc) async {
  p('carrier.part.dart:11:13 ctxFileC');
  final a = 10;
  final u = ctxSrc;
  final r = await givectrl_1__file(a);
  return r;
}

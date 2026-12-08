part of 'fixture.dart';

Future<int> ctxFileE(int ctxSrc) async {
  p('carrier.part.dart:3:13 ctxFileE');
  final a = ctxSrc;
  final u = 20;
  var r = 0;
  await for (final x in genflow_await_for_elem__file(a)) {
    r = x;
  }
  return r;
}

Future<int> ctxFileC(int ctxSrc) async {
  p('carrier.part.dart:14:13 ctxFileC');
  final a = 10;
  final u = ctxSrc;
  var r = 0;
  await for (final x in genctrl_1__file(a)) {
    r = x;
  }
  return r;
}

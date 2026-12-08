import 'package:rivus_bench_rt/rt.dart';

Future<int> ctxPkgE(int ctxSrc) async {
  p('carrier/carrier.dart:3:13 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final r = await Future<int>.value(a);
  return r;
}

Future<int> ctxPkgC(int ctxSrc) async {
  p('carrier/carrier.dart:11:13 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final r = await Future<int>.value(a);
  return r;
}

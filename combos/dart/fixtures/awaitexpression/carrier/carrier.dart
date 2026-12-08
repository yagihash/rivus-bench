import 'package:rivus_bench_rt/rt.dart';

Future<void> ctxPkgE(int ctxSrc) async {
  p('carrier/carrier.dart:3:14 ctxPkgE');
  final a = ctxSrc;
  final u = 20;
  final r = await Future<int>.value(a);
  sink(r);
}

Future<void> ctxPkgC(int ctxSrc) async {
  p('carrier/carrier.dart:11:14 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final r = await Future<int>.value(a);
  sink(r);
}

Future<void> ctxPkgSE(String ctxSrc) async {
  p('carrier/carrier.dart:19:14 ctxPkgSE');
  final a = ctxSrc;
  final u = "c20";
  final r = await Future<String>.value(a);
  sinkString(r);
}

Future<void> ctxPkgSC(String ctxSrc) async {
  p('carrier/carrier.dart:27:14 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  final r = await Future<String>.value(a);
  sinkString(r);
}

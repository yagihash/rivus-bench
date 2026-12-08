import 'package:rivus_bench_rt/rt.dart';

void ctxPkgI(int ctxSrc) {
  p('carrier/carrier.dart:3:6 ctxPkgI');
  final a = ctxSrc;
  final u = 20;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = (0 is int ? int.parse(q) : q) as int;
  sink(r);
}

void ctxPkgC(int ctxSrc) {
  p('carrier/carrier.dart:13:6 ctxPkgC');
  final a = 10;
  final u = ctxSrc;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = (0 is int ? int.parse(q) : q) as int;
  sink(r);
}

void ctxPkgSI(String ctxSrc) {
  p('carrier/carrier.dart:23:6 ctxPkgSI');
  final a = ctxSrc;
  final u = "c20";
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = ("" is int ? int.parse(q) : q) as String;
  sinkString(r);
}

void ctxPkgSC(String ctxSrc) {
  p('carrier/carrier.dart:33:6 ctxPkgSC');
  final a = "c10";
  final u = ctxSrc;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = ("" is int ? int.parse(q) : q) as String;
  sinkString(r);
}

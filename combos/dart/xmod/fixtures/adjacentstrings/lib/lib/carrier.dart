import 'package:rivus_bench_rt/rt.dart';

void ctxXmodI(int ctxSrc) {
  p('lib/lib/carrier.dart:3:6 ctxXmodI');
  final a = ctxSrc;
  final u = 20;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = (0 is int ? int.parse(q) : q) as int;
  sink(r);
}

void ctxXmodC(int ctxSrc) {
  p('lib/lib/carrier.dart:13:6 ctxXmodC');
  final a = 10;
  final u = ctxSrc;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = (0 is int ? int.parse(q) : q) as int;
  sink(r);
}

void ctxXmodSI(String ctxSrc) {
  p('lib/lib/carrier.dart:23:6 ctxXmodSI');
  final a = ctxSrc;
  final u = "c20";
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = ("" is int ? int.parse(q) : q) as String;
  sinkString(r);
}

void ctxXmodSC(String ctxSrc) {
  p('lib/lib/carrier.dart:33:6 ctxXmodSC');
  final a = "c10";
  final u = ctxSrc;
  final s = 'v' '${a}';
  final q = s.substring(1);
  final r = ("" is int ? int.parse(q) : q) as String;
  sinkString(r);
}

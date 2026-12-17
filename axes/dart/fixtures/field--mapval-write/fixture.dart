import 'package:rivus_bench_rt/rt.dart';

// field--mapval-write: for each type a flow function and its control, which differs from it in one line.

class MvInt {
  int a = 30;
  int b = 20;
}

void flow_int() {
  p('fixture.dart:10:6 flow_int');
  final m = <String, MvInt>{};
  (m['k'] ??= MvInt()).a = source();
  sink(m['k']!.a);
}

void ctrl_int() {
  p('fixture.dart:17:6 ctrl_int');
  final m = <String, MvInt>{};
  (m['k'] ??= MvInt()).a = source();
  sink(m['k']!.b);
}

class MvString {
  String a = 'c30';
  String b = 'c20';
}

void flow_string() {
  p('fixture.dart:29:6 flow_string');
  final m = <String, MvString>{};
  (m['k'] ??= MvString()).a = sourceString();
  sinkString(m['k']!.a);
}

void ctrl_string() {
  p('fixture.dart:36:6 ctrl_string');
  final m = <String, MvString>{};
  (m['k'] ??= MvString()).a = sourceString();
  sinkString(m['k']!.b);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};

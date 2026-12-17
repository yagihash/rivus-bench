import 'package:rivus_bench_rt/rt.dart';

// field--mapval-get: for each type a flow function and its control, which differs from it in one line.

class MvInt {
  final int a;
  final int b;
  MvInt(this.a, this.b);
}

void flow_int() {
  p('fixture.dart:11:6 flow_int');
  final m = {'k': MvInt(source(), 20)};
  final v = m['k']!;
  sink(v.a);
}

void ctrl_int() {
  p('fixture.dart:18:6 ctrl_int');
  final m = {'k': MvInt(source(), 20)};
  final v = m['k']!;
  sink(v.b);
}

class MvString {
  final String a;
  final String b;
  MvString(this.a, this.b);
}

void flow_string() {
  p('fixture.dart:31:6 flow_string');
  final m = {'k': MvString(sourceString(), 'c20')};
  final v = m['k']!;
  sinkString(v.a);
}

void ctrl_string() {
  p('fixture.dart:38:6 ctrl_string');
  final m = {'k': MvString(sourceString(), 'c20')};
  final v = m['k']!;
  sinkString(v.b);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};

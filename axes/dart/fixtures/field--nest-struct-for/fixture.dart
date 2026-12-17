import 'package:rivus_bench_rt/rt.dart';

// field--nest-struct-for: for each type a flow function and its control, which differs from it in one line.

class NInInt {
  int b = 20;
}

class NOutInt {
  int a = 30;
  final inner = NInInt();
}

void flow_int() {
  p('fixture.dart:14:6 flow_int');
  final xs = [NOutInt()..inner.b = source()..a = 20];
  for (final e in xs) {
    sink(e.inner.b);
  }
}

void ctrl_int() {
  p('fixture.dart:22:6 ctrl_int');
  final xs = [NOutInt()..inner.b = source()..a = 20];
  for (final e in xs) {
    sink(e.a);
  }
}

class NInString {
  String b = 'c20';
}

class NOutString {
  String a = 'c30';
  final inner = NInString();
}

void flow_string() {
  p('fixture.dart:39:6 flow_string');
  final xs = [NOutString()..inner.b = sourceString()..a = 'c20'];
  for (final e in xs) {
    sinkString(e.inner.b);
  }
}

void ctrl_string() {
  p('fixture.dart:47:6 ctrl_string');
  final xs = [NOutString()..inner.b = sourceString()..a = 'c20'];
  for (final e in xs) {
    sinkString(e.a);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};

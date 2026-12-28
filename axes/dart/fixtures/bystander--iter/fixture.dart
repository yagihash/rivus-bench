import 'package:rivus_bench_rt/rt.dart';

// bystander--iter: for each type a flow function and its control, which differs from it in one line.

class IdleInt implements Iterator<int> {
  @override
  int get current {
    p('fixture.dart:7:11 IdleInt.current');
    return 20;
  }

  @override
  bool moveNext() {
    p('fixture.dart:13:8 IdleInt.moveNext');
    return false;
  }
}

void flow_int() {
  p('fixture.dart:19:6 flow_int');
  final m = {'a': source()};
  final n = {'a': 20};
  for (final e in m.entries) {
    sink(e.value);
  }
}

void ctrl_int() {
  p('fixture.dart:28:6 ctrl_int');
  final m = {'a': source()};
  final n = {'a': 20};
  for (final e in n.entries) {
    sink(e.value);
  }
}

class IdleString implements Iterator<String> {
  @override
  String get current {
    p('fixture.dart:39:14 IdleString.current');
    return 'c20';
  }

  @override
  bool moveNext() {
    p('fixture.dart:45:8 IdleString.moveNext');
    return false;
  }
}

void flow_string() {
  p('fixture.dart:51:6 flow_string');
  final m = {'a': sourceString()};
  final n = {'a': 'c20'};
  for (final e in m.entries) {
    sinkString(e.value);
  }
}

void ctrl_string() {
  p('fixture.dart:60:6 ctrl_string');
  final m = {'a': sourceString()};
  final n = {'a': 'c20'};
  for (final e in n.entries) {
    sinkString(e.value);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};

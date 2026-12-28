import 'dart:collection';
import 'package:rivus_bench_rt/rt.dart';

// bystander--list: for each type a flow function and its control, which differs from it in one line.

class IdleInt extends ListBase<int> {
  @override
  int get length {
    p('fixture.dart:8:11 IdleInt.length');
    return 0;
  }

  @override
  set length(int n) {
    p('fixture.dart:14:7 IdleInt.length');
  }

  @override
  int operator [](int i) {
    p('fixture.dart:19:16 IdleInt.[]');
    return 20;
  }

  @override
  void operator []=(int i, int v) {
    p('fixture.dart:25:17 IdleInt.[]=');
  }
}

void flow_int() {
  p('fixture.dart:30:6 flow_int');
  final l = [source()];
  final m = [20];
  sink(l.cast<int>().first);
}

void ctrl_int() {
  p('fixture.dart:37:6 ctrl_int');
  final l = [source()];
  final m = [20];
  sink(m.cast<int>().first);
}

class IdleString extends ListBase<String> {
  @override
  int get length {
    p('fixture.dart:46:11 IdleString.length');
    return 0;
  }

  @override
  set length(int n) {
    p('fixture.dart:52:7 IdleString.length');
  }

  @override
  String operator [](int i) {
    p('fixture.dart:57:19 IdleString.[]');
    return 'c20';
  }

  @override
  void operator []=(int i, String v) {
    p('fixture.dart:63:17 IdleString.[]=');
  }
}

void flow_string() {
  p('fixture.dart:68:6 flow_string');
  final l = [sourceString()];
  final m = ['c20'];
  sinkString(l.cast<String>().first);
}

void ctrl_string() {
  p('fixture.dart:75:6 ctrl_string');
  final l = [sourceString()];
  final m = ['c20'];
  sinkString(m.cast<String>().first);
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};

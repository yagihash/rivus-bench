import 'package:rb_hostdep/rb_hostdep.dart';
import 'package:rivus_bench_rt/rt.dart';

// throwdep--callback: for each type a flow function and its control, which differs from it in one line.

void flow_int() {
  p('fixture.dart:6:6 flow_int');
  final held = source();
  final other = 20;
  try {
    run(() => throw DepError(held)); // @p 14-34 fixture.dart:11:9 func-lit
  } on DepError catch (e) {
    sink(e.value as int);
  }
}

void ctrl_int() {
  p('fixture.dart:17:6 ctrl_int');
  final held = source();
  final other = 20;
  try {
    run(() => throw DepError(other)); // @p 14-35 fixture.dart:22:9 func-lit
  } on DepError catch (e) {
    sink(e.value as int);
  }
}

void flow_string() {
  p('fixture.dart:28:6 flow_string');
  final held = sourceString();
  final other = 'c20';
  try {
    run(() => throw DepError(held)); // @p 14-34 fixture.dart:33:9 func-lit
  } on DepError catch (e) {
    sinkString(e.value as String);
  }
}

void ctrl_string() {
  p('fixture.dart:39:6 ctrl_string');
  final held = sourceString();
  final other = 'c20';
  try {
    run(() => throw DepError(other)); // @p 14-35 fixture.dart:44:9 func-lit
  } on DepError catch (e) {
    sinkString(e.value as String);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};

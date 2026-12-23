import 'package:rb_hostdep/rb_hostdep.dart';
import 'package:rivus_bench_rt/rt.dart';

// throwdep--async: for each type a flow function and its control, which differs from it in one line.

Future<void> flow_int() async {
  p('fixture.dart:6:14 flow_int');
  final held = source();
  final other = 20;
  try {
    await fetchLater(held);
  } on DepError catch (e) {
    sink(e.value as int);
  }
}

Future<void> ctrl_int() async {
  p('fixture.dart:17:14 ctrl_int');
  final held = source();
  final other = 20;
  try {
    await fetchLater(other);
  } on DepError catch (e) {
    sink(e.value as int);
  }
}

Future<void> flow_string() async {
  p('fixture.dart:28:14 flow_string');
  final held = sourceString();
  final other = 'c20';
  try {
    await fetchLater(held);
  } on DepError catch (e) {
    sinkString(e.value as String);
  }
}

Future<void> ctrl_string() async {
  p('fixture.dart:39:14 ctrl_string');
  final held = sourceString();
  final other = 'c20';
  try {
    await fetchLater(other);
  } on DepError catch (e) {
    sinkString(e.value as String);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};

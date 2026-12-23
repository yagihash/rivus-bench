import 'package:rivus_bench_rt/rt.dart';

// throwstd--future-error: for each type a flow function and its control, which differs from it in one line.

Future<void> flow_int() async {
  p('fixture.dart:5:14 flow_int');
  final v = source();
  try {
    await Future<int>.error(v);
  } on Object catch (e) {
    sink(e as int);
  }
}

Future<void> ctrl_int() async {
  p('fixture.dart:15:14 ctrl_int');
  final v = source();
  try {
    await Future<int>.error(20);
  } on Object catch (e) {
    sink(e as int);
  }
}

Future<void> flow_string() async {
  p('fixture.dart:25:14 flow_string');
  final v = sourceString();
  try {
    await Future<String>.error(v);
  } on Object catch (e) {
    sinkString(e as String);
  }
}

Future<void> ctrl_string() async {
  p('fixture.dart:35:14 ctrl_string');
  final v = sourceString();
  try {
    await Future<String>.error('c20');
  } on Object catch (e) {
    sinkString(e as String);
  }
}

final Map<String, dynamic Function()> flowVariants = {'flow_int': flow_int, 'ctrl_int': ctrl_int, 'flow_string': flow_string, 'ctrl_string': ctrl_string};

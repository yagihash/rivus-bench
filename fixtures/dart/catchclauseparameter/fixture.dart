import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // The second parameter of a catch clause is the stack trace.
  try {
    t(2);
    if (d()) {
      throw 1;
    }
    t(3);
  } catch (e, s) {
    t(4);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_catch_param_value() {
  p('fixture.dart:21:6 flow_catch_param_value');
  final u = 30;
  var x = 20;
  try {
    throw source();
  } catch (e, s) {
    x = (e as int) + (s.toString().isEmpty ? 1 : 0);
  }
  sink(x);
}

void ctrl_1() {
  p('fixture.dart:33:6 ctrl_1');
  final u = 30;
  var x = source();
  try {
    throw 10;
  } catch (e, s) {
    x = (e as int) + (s.toString().isEmpty ? 1 : 0);
  }
  sink(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_catch_param_value': flow_catch_param_value, 'ctrl_1': ctrl_1};

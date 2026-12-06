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

void ctrl_1() {
  p('fixture.dart:21:6 ctrl_1');
  final u = 20;
  try {
    throw source();
  } catch (e, s) {
    sink(s is StackTrace ? u : -5);
  }
}

final Map<String, dynamic Function()> flowVariants = {'ctrl_1': ctrl_1};

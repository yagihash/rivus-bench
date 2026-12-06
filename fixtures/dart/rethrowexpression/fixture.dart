import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  try {
    t(2);
    try {
      t(3);
      if (d()) {
        throw 1;
      }
      t(4);
    } catch (e) {
      t(5);
      if (d()) {
        rethrow;
      }
      t(6);
    }
    t(7);
  } catch (e) {
    t(8);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_rethrown_param() {
  p('fixture.dart:30:6 flow_rethrown_param');
  final u = 30;
  var x = 20;
  try {
    try {
      throw source();
    } catch (e) {
      rethrow;
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

void ctrl_1() {
  p('fixture.dart:46:6 ctrl_1');
  final u = 30;
  var x = source();
  try {
    try {
      throw 10;
    } catch (e) {
      rethrow;
    }
  } on int catch (e) {
    x = e;
  }
  sink(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_rethrown_param': flow_rethrown_param, 'ctrl_1': ctrl_1};

import 'package:rivus_bench_rt/rt.dart';

class Box {
  int _n = 0;

  int bump(int by) {
    p('fixture.dart:6:7 Box.bump');
    t(2);
    return _n += by;
  }

  int twice() => _n * 2; // @p 17-23 fixture.dart:12:7 Box.twice

  static int make() {
    p('fixture.dart:14:14 Box.make');
    t(3);
    return 1;
  }
}

void fixture() {
  p('fixture.dart:21:6 fixture');
  t(1);
  final b = Box();
  final x = b.bump(1);
  if (d()) {
    b.twice();
  }
  final y = Box.make();
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Mtflow_method_arg_result {
  int pass(int v) {
    p('fixture.dart:36:7 Mtflow_method_arg_result.pass');
    return v;
  }
}

void flow_method_arg_result() {
  p('fixture.dart:42:6 flow_method_arg_result');
  final a = source();
  final u = 20;
  final o = Mtflow_method_arg_result();
  final r = o.pass(a);
  sink(r);
}

class Mtctrl_1 {
  int pass(int v) {
    p('fixture.dart:52:7 Mtctrl_1.pass');
    return v;
  }
}

void ctrl_1() {
  p('fixture.dart:58:6 ctrl_1');
  final a = 10;
  final u = source();
  final o = Mtctrl_1();
  final r = o.pass(a);
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_method_arg_result': flow_method_arg_result, 'ctrl_1': ctrl_1};

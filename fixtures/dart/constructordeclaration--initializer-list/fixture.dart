import 'package:rivus_bench_rt/rt.dart';

// A new object runs its constructor in this order: the field initializers of the class body,
// the initializer list as written, the super constructor, then the body. Each step is a call
// mN() with its own mark, so that the order shows in the control flow.
class Acc {
  int c = m2();
  final int a;
  final int b;

  Acc(int v)
      : a = m3(),
        assert(v >= 0),
        b = d()
            ? m4()
            : m5() {
    p('fixture.dart:11:3 Acc');
    t(6);
  }
}

void fixture() {
  p('fixture.dart:22:6 fixture');
  t(1);
  var o = Acc(1);
  t(9);
}

int m2() {
  p('fixture.dart:29:5 m2');
  t(2);
  return 2;
}

int m3() {
  p('fixture.dart:35:5 m3');
  t(3);
  return 3;
}

int m4() {
  p('fixture.dart:41:5 m4');
  t(4);
  return 4;
}

int m5() {
  p('fixture.dart:47:5 m5');
  t(5);
  return 5;
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Ilflow_init_list_arg_field {
  final int a;
  final int b;
  Ilflow_init_list_arg_field(int v) : a = v, b = 5;
}

void flow_init_list_arg_field() {
  p('fixture.dart:61:6 flow_init_list_arg_field');
  final a = source();
  final u = 20;
  final r = Ilflow_init_list_arg_field(a).a;
  sink(r);
}

class Ilctrl_1 {
  final int a;
  final int b;
  Ilctrl_1(int v) : a = v, b = 5;
}

void ctrl_1() {
  p('fixture.dart:75:6 ctrl_1');
  final a = 10;
  final u = source();
  final r = Ilctrl_1(a).a;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_init_list_arg_field': flow_init_list_arg_field, 'ctrl_1': ctrl_1};

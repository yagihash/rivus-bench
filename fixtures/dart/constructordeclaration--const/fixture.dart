import 'package:rivus_bench_rt/rt.dart';

// A new object runs its constructor in this order: the field initializers of the class body,
// the initializer list as written, the super constructor, then the body. Each step is a call
// mN() with its own mark, so that the order shows in the control flow.
class K {
  final int a;
  final int b;
  const K(this.a) : b = 2;

  int get sum {
    p('fixture.dart:11:11 K.sum');
    t(3);
    return a + b;
  }
}

void fixture() {
  p('fixture.dart:18:6 fixture');
  t(1);
  // A constant object is built at compile time: no constructor runs for it.
  final a = m2();
  final k = d()
      ? const K(1)
      : K(a);
  var s = k.sum;
  t(9);
}

int m2() {
  p('fixture.dart:30:5 m2');
  t(2);
  return 2;
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Kflow_const_arg_getter {
  final int a;
  final int b;
  const Kflow_const_arg_getter(this.a) : b = 0;

  int get sum {
    p('fixture.dart:43:11 Kflow_const_arg_getter.sum');
    return a + b;
  }
}

void flow_const_arg_getter() {
  p('fixture.dart:49:6 flow_const_arg_getter');
  final a = source();
  final u = 20;
  final r = Kflow_const_arg_getter(a).sum;
  sink(r);
}

class Kflow_const_arg_getter_string {
  final String a;
  final String b;
  const Kflow_const_arg_getter_string(this.a) : b = "";

  String get sum {
    p('fixture.dart:62:14 Kflow_const_arg_getter_string.sum');
    return a + b;
  }
}

void flow_const_arg_getter_string() {
  p('fixture.dart:68:6 flow_const_arg_getter_string');
  final a = sourceString();
  final u = "c20";
  final r = Kflow_const_arg_getter_string(a).sum;
  sinkString(r);
}

class Kctrl_1 {
  final int a;
  final int b;
  const Kctrl_1(this.a) : b = 0;

  int get sum {
    p('fixture.dart:81:11 Kctrl_1.sum');
    return a + b;
  }
}

void ctrl_1() {
  p('fixture.dart:87:6 ctrl_1');
  final a = 10;
  final u = source();
  final r = Kctrl_1(a).sum;
  sink(r);
}

class Kctrl_2 {
  final String a;
  final String b;
  const Kctrl_2(this.a) : b = "";

  String get sum {
    p('fixture.dart:100:14 Kctrl_2.sum');
    return a + b;
  }
}

void ctrl_2() {
  p('fixture.dart:106:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final r = Kctrl_2(a).sum;
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_const_arg_getter': flow_const_arg_getter, 'flow_const_arg_getter_string': flow_const_arg_getter_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};

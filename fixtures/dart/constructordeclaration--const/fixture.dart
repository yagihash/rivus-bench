import '../../../harness/rt/dart/rt.dart';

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

void flow_const_arg_getter() {
  p('fixture.dart:38:6 flow_const_arg_getter');
  final a = source();
  final u = 20;
  final r = K(a).sum;
  sink(r);
}

void ctrl_1() {
  p('fixture.dart:46:6 ctrl_1');
  final a = 10;
  final u = source();
  final r = K(a).sum;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_const_arg_getter': flow_const_arg_getter, 'ctrl_1': ctrl_1};

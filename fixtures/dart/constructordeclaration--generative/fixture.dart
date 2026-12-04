import '../../../harness/rt/dart/rt.dart';

// A new object runs its constructor in this order: the field initializers of the class body,
// the initializer list as written, the super constructor, then the body. Each step is a call
// mN() with its own mark, so that the order shows in the control flow.
class Pt {
  int x = m2();
  final int w;
  int y;

  Pt(int v)
      : w = v,
        y = m3() {
    p('fixture.dart:11:3 Pt');
    t(4);
  }

  Pt.origin()
      : w = 0,
        y = m5() {
    p('fixture.dart:18:6 Pt.origin');
    t(6);
  }
}

void fixture() {
  p('fixture.dart:26:6 fixture');
  t(1);
  var pt = Pt(1);
  if (d()) {
    pt = Pt.origin();
  }
  t(9);
}

int m2() {
  p('fixture.dart:36:5 m2');
  t(2);
  return 2;
}

int m3() {
  p('fixture.dart:42:5 m3');
  t(3);
  return 3;
}

int m5() {
  p('fixture.dart:48:5 m5');
  t(5);
  return 5;
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_generative_arg_field() {
  p('fixture.dart:56:6 flow_generative_arg_field');
  final a = source();
  final u = 20;
  final r = Pt(a).w;
  sink(r);
}

void ctrl_1() {
  p('fixture.dart:64:6 ctrl_1');
  final a = 10;
  final u = source();
  final r = Pt(a).w;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_generative_arg_field': flow_generative_arg_field, 'ctrl_1': ctrl_1};

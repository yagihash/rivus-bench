import '../../../harness/rt/dart/rt.dart';

// super(...) is the last entry of the initializer list: the entries before it run first, then
// its arguments, then the super constructor, then the body. super(...) calls the unnamed
// constructor of the superclass, super.other(...) a named one.
class Base {
  final int a;
  Base(this.a) {
    p('fixture.dart:8:3 Base');
    t(4);
  }

  Base.other(this.a) {
    p('fixture.dart:13:8 Base.other');
    t(6);
  }
}

class Derived extends Base {
  final int b;

  Derived(int v)
      : b = m2(),
        super(
            m3() + v) {
    p('fixture.dart:22:3 Derived');
    t(5);
  }

  Derived.other(int v)
      : b = m4(),
        super.other(
            m5() + v) {
    p('fixture.dart:30:11 Derived.other');
    t(7);
  }
}

void fixture() {
  p('fixture.dart:39:6 fixture');
  t(1);
  var o = Derived(1);
  if (d()) {
    o = Derived.other(2);
  }
  t(9);
}

int m2() {
  p('fixture.dart:49:5 m2');
  t(2);
  return 2;
}

int m3() {
  p('fixture.dart:55:5 m3');
  t(3);
  return 3;
}

int m4() {
  p('fixture.dart:61:5 m4');
  t(4);
  return 4;
}

int m5() {
  p('fixture.dart:67:5 m5');
  t(5);
  return 5;
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_super_call_arg_field() {
  p('fixture.dart:75:6 flow_super_call_arg_field');
  final a = source();
  final u = 20;
  final r = Derived(a).a;
  sink(r);
}

void ctrl_1() {
  p('fixture.dart:83:6 ctrl_1');
  final a = 10;
  final u = source();
  final r = Derived(a).a;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_super_call_arg_field': flow_super_call_arg_field, 'ctrl_1': ctrl_1};

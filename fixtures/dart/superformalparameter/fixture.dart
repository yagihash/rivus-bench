import '../../../harness/rt/dart/rt.dart';

// A super formal parameter passes its argument to the super constructor. The initializer
// list has no super(...) entry, so the super constructor is called implicitly, after the list.
class Base {
  final int a;
  Base(this.a) {
    p('fixture.dart:7:3 Base');
    t(3);
  }
}

class Derived extends Base {
  final int b;

  Derived(super.a)
      : b = m2() {
    p('fixture.dart:16:3 Derived');
    t(4);
  }
}

void fixture() {
  p('fixture.dart:23:6 fixture');
  t(1);
  var o = Derived(1);
  t(9);
}

int m2() {
  p('fixture.dart:30:5 m2');
  t(2);
  return 2;
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_superformal_arg_field() {
  p('fixture.dart:38:6 flow_superformal_arg_field');
  final a = source();
  final u = 20;
  final r = Derived(a).a;
  sink(r);
}

void ctrl_1() {
  p('fixture.dart:46:6 ctrl_1');
  final a = 10;
  final u = source();
  final r = Derived(a).a;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_superformal_arg_field': flow_superformal_arg_field, 'ctrl_1': ctrl_1};

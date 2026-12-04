import '../../../harness/rt/dart/rt.dart';

// A new object runs its constructor in this order: the field initializers of the class body,
// the initializer list as written, the super constructor, then the body. Each step is a call
// mN() with its own mark, so that the order shows in the control flow.
abstract class Shape {
  int get n;

  factory Shape(int n) {
    p('fixture.dart:9:11 Shape');
    t(2);
    if (d()) {
      return Circle(n);
    }
    return Square(n);
  }
}

class Circle implements Shape {
  final int n;
  Circle(this.n) {
    p('fixture.dart:21:3 Circle');
    t(3);
  }
}

class Square implements Shape {
  final int n;
  Square(this.n) {
    p('fixture.dart:29:3 Square');
    t(4);
  }
}

void fixture() {
  p('fixture.dart:35:6 fixture');
  t(1);
  var s = Shape(1);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_factory_arg_field() {
  p('fixture.dart:44:6 flow_factory_arg_field');
  final a = source();
  final u = 20;
  final r = Shape(a).n;
  sink(r);
}

void ctrl_1() {
  p('fixture.dart:52:6 ctrl_1');
  final a = 10;
  final u = source();
  final r = Shape(a).n;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_factory_arg_field': flow_factory_arg_field, 'ctrl_1': ctrl_1};

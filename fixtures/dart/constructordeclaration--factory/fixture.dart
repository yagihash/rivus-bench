import 'package:rivus_bench_rt/rt.dart';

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

class Shapeflow_factory_arg_field {
  final int n;
  Shapeflow_factory_arg_field._(this.n);

  factory Shapeflow_factory_arg_field(int n) {
    p('fixture.dart:48:11 Shapeflow_factory_arg_field');
    return Shapeflow_factory_arg_field._(n);
  }
}

void flow_factory_arg_field() {
  p('fixture.dart:54:6 flow_factory_arg_field');
  final a = source();
  final u = 20;
  final r = Shapeflow_factory_arg_field(a).n;
  sink(r);
}

class Shapeflow_factory_arg_field_string {
  final String n;
  Shapeflow_factory_arg_field_string._(this.n);

  factory Shapeflow_factory_arg_field_string(String n) {
    p('fixture.dart:66:11 Shapeflow_factory_arg_field_string');
    return Shapeflow_factory_arg_field_string._(n);
  }
}

void flow_factory_arg_field_string() {
  p('fixture.dart:72:6 flow_factory_arg_field_string');
  final a = sourceString();
  final u = "c20";
  final r = Shapeflow_factory_arg_field_string(a).n;
  sinkString(r);
}

class Shapectrl_1 {
  final int n;
  Shapectrl_1._(this.n);

  factory Shapectrl_1(int n) {
    p('fixture.dart:84:11 Shapectrl_1');
    return Shapectrl_1._(n);
  }
}

void ctrl_1() {
  p('fixture.dart:90:6 ctrl_1');
  final a = 10;
  final u = source();
  final r = Shapectrl_1(a).n;
  sink(r);
}

class Shapectrl_2 {
  final String n;
  Shapectrl_2._(this.n);

  factory Shapectrl_2(String n) {
    p('fixture.dart:102:11 Shapectrl_2');
    return Shapectrl_2._(n);
  }
}

void ctrl_2() {
  p('fixture.dart:108:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final r = Shapectrl_2(a).n;
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_factory_arg_field': flow_factory_arg_field, 'flow_factory_arg_field_string': flow_factory_arg_field_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};

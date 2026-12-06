import 'package:rivus_bench_rt/rt.dart';

// Objects are made by a creation expression (written with `new`, `const` or neither), whose
// constructor name may carry a selector; a constructor can also be torn off and called later.
class Box {
  final int n;
  Box(this.n) {
    p('fixture.dart:7:3 Box');
    t(2);
  }

  Box.named(this.n) {
    p('fixture.dart:12:7 Box.named');
    t(3);
  }
}

class Pair<T> {
  final T a;
  Pair(this.a) {
    p('fixture.dart:20:3 Pair');
    t(4);
  }
}

void fixture() {
  p('fixture.dart:26:6 fixture');
  t(1);
  // Torn-off constructors, called later: through a variable and by the SDK.
  var f = Box.new;
  var g = Box.named;
  var p = Pair<int>.new;
  var a = f(1);
  if (d()) {
    a = g(2);
  }
  var q = p(3);
  var xs = [5]
      .map(Box.new)
      .toList();
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Bxflow_tearoff_arg_field {
  final int n;
  Bxflow_tearoff_arg_field.named(this.n);
}

void flow_tearoff_arg_field() {
  p('fixture.dart:51:6 flow_tearoff_arg_field');
  final a = source();
  final u = 20;
  final f = Bxflow_tearoff_arg_field.named;
  final r = f(a).n;
  sink(r);
}

class Bxflow_tearoff_arg_field_string {
  final String n;
  Bxflow_tearoff_arg_field_string.named(this.n);
}

void flow_tearoff_arg_field_string() {
  p('fixture.dart:65:6 flow_tearoff_arg_field_string');
  final a = sourceString();
  final u = "c20";
  final f = Bxflow_tearoff_arg_field_string.named;
  final r = f(a).n;
  sinkString(r);
}

class Bxctrl_1 {
  final int n;
  Bxctrl_1.named(this.n);
}

void ctrl_1() {
  p('fixture.dart:79:6 ctrl_1');
  final a = 10;
  final u = source();
  final f = Bxctrl_1.named;
  final r = f(a).n;
  sink(r);
}

class Bxctrl_2 {
  final String n;
  Bxctrl_2.named(this.n);
}

void ctrl_2() {
  p('fixture.dart:93:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final f = Bxctrl_2.named;
  final r = f(a).n;
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_tearoff_arg_field': flow_tearoff_arg_field, 'flow_tearoff_arg_field_string': flow_tearoff_arg_field_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};

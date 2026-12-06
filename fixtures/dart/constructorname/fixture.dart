import 'package:rivus_bench_rt/rt.dart';

// Objects are made by a creation expression (written with `new`, `const` or neither), whose
// constructor name may carry a selector; a constructor can also be torn off and called later.
// The name of the constructor is the type with its type arguments, and `.name` for a named one.
class Pair<T> {
  final T a;
  Pair(this.a) {
    p('fixture.dart:8:3 Pair');
    t(2);
  }

  Pair.of(this.a) {
    p('fixture.dart:13:8 Pair.of');
    t(3);
  }
}

void fixture() {
  p('fixture.dart:19:6 fixture');
  t(1);
  var p = Pair<int>(1);
  if (d()) {
    p = new Pair<int>.of(2);
  } else {
    p = Pair<int>.of(3);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Pairflow_named_arg_field<T> {
  final T a;
  Pairflow_named_arg_field.of(this.a);
}

void flow_named_arg_field() {
  p('fixture.dart:38:6 flow_named_arg_field');
  final a = source();
  final u = 20;
  final r = new Pairflow_named_arg_field<int>.of(a).a;
  sink(r);
}

class Pairflow_named_arg_field_string<T> {
  final T a;
  Pairflow_named_arg_field_string.of(this.a);
}

void flow_named_arg_field_string() {
  p('fixture.dart:51:6 flow_named_arg_field_string');
  final a = sourceString();
  final u = "c20";
  final r = new Pairflow_named_arg_field_string<String>.of(a).a;
  sinkString(r);
}

class Pairctrl_1<T> {
  final T a;
  Pairctrl_1.of(this.a);
}

void ctrl_1() {
  p('fixture.dart:64:6 ctrl_1');
  final a = 10;
  final u = source();
  final r = new Pairctrl_1<int>.of(a).a;
  sink(r);
}

class Pairctrl_2<T> {
  final T a;
  Pairctrl_2.of(this.a);
}

void ctrl_2() {
  p('fixture.dart:77:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final r = new Pairctrl_2<String>.of(a).a;
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_named_arg_field': flow_named_arg_field, 'flow_named_arg_field_string': flow_named_arg_field_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};

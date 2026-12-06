import 'package:rivus_bench_rt/rt.dart';

// The initializer list runs as written, after the field initializers of the class body and
// before the body; `this.a = ...` and `a = ...` are the same entry.
class Fi {
  int c = m2();
  final int a;
  final int b;

  Fi(int v)
      : a = m3(),
        this.b = d()
            ? m4()
            : v {
    p('fixture.dart:10:3 Fi');
    t(5);
  }
}

void fixture() {
  p('fixture.dart:20:6 fixture');
  t(1);
  var o = Fi(1);
  t(9);
}

int m2() {
  p('fixture.dart:27:5 m2');
  t(2);
  return 2;
}

int m3() {
  p('fixture.dart:33:5 m3');
  t(3);
  return 3;
}

int m4() {
  p('fixture.dart:39:5 m4');
  t(4);
  return 4;
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Fiflow_init_arg_field {
  final int b;
  Fiflow_init_arg_field(int v) : this.b = v;
}

void flow_init_arg_field() {
  p('fixture.dart:52:6 flow_init_arg_field');
  final a = source();
  final u = 20;
  final r = Fiflow_init_arg_field(a).b;
  sink(r);
}

class Fiflow_init_arg_field_string {
  final String b;
  Fiflow_init_arg_field_string(String v) : this.b = v;
}

void flow_init_arg_field_string() {
  p('fixture.dart:65:6 flow_init_arg_field_string');
  final a = sourceString();
  final u = "c20";
  final r = Fiflow_init_arg_field_string(a).b;
  sinkString(r);
}

class Fictrl_1 {
  final int b;
  Fictrl_1(int v) : this.b = v;
}

void ctrl_1() {
  p('fixture.dart:78:6 ctrl_1');
  final a = 10;
  final u = source();
  final r = Fictrl_1(a).b;
  sink(r);
}

class Fictrl_2 {
  final String b;
  Fictrl_2(String v) : this.b = v;
}

void ctrl_2() {
  p('fixture.dart:91:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final r = Fictrl_2(a).b;
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_init_arg_field': flow_init_arg_field, 'flow_init_arg_field_string': flow_init_arg_field_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};

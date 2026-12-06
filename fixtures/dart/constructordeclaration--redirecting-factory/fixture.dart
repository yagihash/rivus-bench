import 'package:rivus_bench_rt/rt.dart';

// A new object runs its constructor in this order: the field initializers of the class body,
// the initializer list as written, the super constructor, then the body. Each step is a call
// mN() with its own mark, so that the order shows in the control flow.
class Dot {
  final int n;

  factory Dot(int n) = Dot._;
  factory Dot.big(int n) = Dot.named;

  Dot._(this.n) {
    p('fixture.dart:12:7 Dot._');
    t(2);
  }

  Dot.named(this.n) {
    p('fixture.dart:17:7 Dot.named');
    t(3);
  }
}

void fixture() {
  p('fixture.dart:23:6 fixture');
  t(1);
  var a = Dot(1);
  if (d()) {
    a = Dot.big(2);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Dotflow_redirect_arg_field {
  final int n;

  factory Dotflow_redirect_arg_field(int n) = Dotflow_redirect_arg_field._;

  Dotflow_redirect_arg_field._(this.n);
}

void flow_redirect_arg_field() {
  p('fixture.dart:43:6 flow_redirect_arg_field');
  final a = source();
  final u = 20;
  final r = Dotflow_redirect_arg_field(a).n;
  sink(r);
}

class Dotflow_redirect_arg_field_string {
  final String n;

  factory Dotflow_redirect_arg_field_string(String n) = Dotflow_redirect_arg_field_string._;

  Dotflow_redirect_arg_field_string._(this.n);
}

void flow_redirect_arg_field_string() {
  p('fixture.dart:59:6 flow_redirect_arg_field_string');
  final a = sourceString();
  final u = "c20";
  final r = Dotflow_redirect_arg_field_string(a).n;
  sinkString(r);
}

class Dotctrl_1 {
  final int n;

  factory Dotctrl_1(int n) = Dotctrl_1._;

  Dotctrl_1._(this.n);
}

void ctrl_1() {
  p('fixture.dart:75:6 ctrl_1');
  final a = 10;
  final u = source();
  final r = Dotctrl_1(a).n;
  sink(r);
}

class Dotctrl_2 {
  final String n;

  factory Dotctrl_2(String n) = Dotctrl_2._;

  Dotctrl_2._(this.n);
}

void ctrl_2() {
  p('fixture.dart:91:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final r = Dotctrl_2(a).n;
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_redirect_arg_field': flow_redirect_arg_field, 'flow_redirect_arg_field_string': flow_redirect_arg_field_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};

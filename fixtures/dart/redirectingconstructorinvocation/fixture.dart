import 'package:rivus_bench_rt/rt.dart';

// A constructor with this(...) has no initializer list of its own and no body: its argument
// is evaluated, then the target constructor runs its list and its body. this(...) without a
// name redirects to the unnamed constructor, this.named(...) to a named one.
class Rc {
  final int a;
  final int b;

  Rc(int v)
      : this.named(
          m2(),
          v);

  Rc.named(int x, int y)
      : a = m3(),
        b = x + y {
    p('fixture.dart:15:6 Rc.named');
    t(4);
  }
}

// The unnamed target has a body, so that the call of this(...) is observed.
class Rd {
  final int a;

  Rd(int x)
      : a = x {
    p('fixture.dart:27:3 Rd');
    t(6);
  }

  Rd.again(int v)
      : this(
          m5() + v);
}

void fixture() {
  p('fixture.dart:38:6 fixture');
  t(1);
  var o = Rc(1);
  if (d()) {
    var r = Rd.again(2);
  }
  t(9);
}

int m2() {
  p('fixture.dart:48:5 m2');
  t(2);
  return 2;
}

int m3() {
  p('fixture.dart:54:5 m3');
  t(3);
  return 3;
}

int m5() {
  p('fixture.dart:60:5 m5');
  t(5);
  return 5;
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Rcflow_redirect_arg_field {
  final int b;

  Rcflow_redirect_arg_field(int v)
      : this.named(v);

  Rcflow_redirect_arg_field.named(int y) : b = y {
    p('fixture.dart:74:29 Rcflow_redirect_arg_field.named');
  }
}

void flow_redirect_arg_field() {
  p('fixture.dart:79:6 flow_redirect_arg_field');
  final a = source();
  final u = 20;
  final r = Rcflow_redirect_arg_field(a).b;
  sink(r);
}

class Rcflow_redirect_arg_field_string {
  final String b;

  Rcflow_redirect_arg_field_string(String v)
      : this.named(v);

  Rcflow_redirect_arg_field_string.named(String y) : b = y {
    p('fixture.dart:93:36 Rcflow_redirect_arg_field_string.named');
  }
}

void flow_redirect_arg_field_string() {
  p('fixture.dart:98:6 flow_redirect_arg_field_string');
  final a = sourceString();
  final u = "c20";
  final r = Rcflow_redirect_arg_field_string(a).b;
  sinkString(r);
}

class Rcctrl_1 {
  final int b;

  Rcctrl_1(int v)
      : this.named(v);

  Rcctrl_1.named(int y) : b = y {
    p('fixture.dart:112:12 Rcctrl_1.named');
  }
}

void ctrl_1() {
  p('fixture.dart:117:6 ctrl_1');
  final a = 10;
  final u = source();
  final r = Rcctrl_1(a).b;
  sink(r);
}

class Rcctrl_2 {
  final String b;

  Rcctrl_2(String v)
      : this.named(v);

  Rcctrl_2.named(String y) : b = y {
    p('fixture.dart:131:12 Rcctrl_2.named');
  }
}

void ctrl_2() {
  p('fixture.dart:136:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final r = Rcctrl_2(a).b;
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_redirect_arg_field': flow_redirect_arg_field, 'flow_redirect_arg_field_string': flow_redirect_arg_field_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};

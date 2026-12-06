import 'package:rivus_bench_rt/rt.dart';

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

class Ptflow_generative_arg_field {
  final int w;

  Ptflow_generative_arg_field(int v) : w = v {
    p('fixture.dart:59:3 Ptflow_generative_arg_field');
  }
}

void flow_generative_arg_field() {
  p('fixture.dart:64:6 flow_generative_arg_field');
  final a = source();
  final u = 20;
  final r = Ptflow_generative_arg_field(a).w;
  sink(r);
}

class Ptflow_generative_arg_field_string {
  final String w;

  Ptflow_generative_arg_field_string(String v) : w = v {
    p('fixture.dart:75:3 Ptflow_generative_arg_field_string');
  }
}

void flow_generative_arg_field_string() {
  p('fixture.dart:80:6 flow_generative_arg_field_string');
  final a = sourceString();
  final u = "c20";
  final r = Ptflow_generative_arg_field_string(a).w;
  sinkString(r);
}

class Ptctrl_1 {
  final int w;

  Ptctrl_1(int v) : w = v {
    p('fixture.dart:91:3 Ptctrl_1');
  }
}

void ctrl_1() {
  p('fixture.dart:96:6 ctrl_1');
  final a = 10;
  final u = source();
  final r = Ptctrl_1(a).w;
  sink(r);
}

class Ptctrl_2 {
  final String w;

  Ptctrl_2(String v) : w = v {
    p('fixture.dart:107:3 Ptctrl_2');
  }
}

void ctrl_2() {
  p('fixture.dart:112:6 ctrl_2');
  final a = "c10";
  final u = sourceString();
  final r = Ptctrl_2(a).w;
  sinkString(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_generative_arg_field': flow_generative_arg_field, 'flow_generative_arg_field_string': flow_generative_arg_field_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};

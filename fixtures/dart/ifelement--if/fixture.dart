import 'package:rivus_bench_rt/rt.dart';

// Each mark of a literal is made by its own helper mN(), so that it has its own line.
// Elements and fields are evaluated in the order they are written.
void fixture() {
  p('fixture.dart:5:6 fixture');
  t(1);
  final l = [
    m2(),
    if (d())
      m3(),
    if (d())
      m4()
    else
      m5(),
    m6(),
  ];
  t(10 + l.length);
  t(9);
}

int m2() {
  p('fixture.dart:22:5 m2');
  t(2);
  return 2;
}

int m3() {
  p('fixture.dart:28:5 m3');
  t(3);
  return 3;
}

int m4() {
  p('fixture.dart:34:5 m4');
  t(4);
  return 4;
}

int m5() {
  p('fixture.dart:40:5 m5');
  t(5);
  return 5;
}

int m6() {
  p('fixture.dart:46:5 m6');
  t(6);
  return 6;
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_ifel_then() {
  p('fixture.dart:54:6 flow_ifel_then');
  final c = 30;
  final u = 40;
  final l = [10, if (c >= 0 && d()) source()];
  sink(l.last);
}

void flow_ifel_skip() {
  p('fixture.dart:62:6 flow_ifel_skip');
  final c = 30;
  final u = 40;
  final l = [source(), if (c >= 0 && d()) 20];
  sink(l.last);
}

void flow_ifel_cond() {
  p('fixture.dart:70:6 flow_ifel_cond');
  final c = source();
  final u = 40;
  final l = [10, if (c >= 0 && d()) 20];
  sink(l.last);
}

void flow_ifel_then_string() {
  p('fixture.dart:78:6 flow_ifel_then_string');
  final c = 30;
  final u = "c40";
  final l = ["c10", if (c >= 0 && d()) sourceString()];
  sinkString(l.last);
}

void flow_ifel_skip_string() {
  p('fixture.dart:86:6 flow_ifel_skip_string');
  final c = 30;
  final u = "c40";
  final l = [sourceString(), if (c >= 0 && d()) "c20"];
  sinkString(l.last);
}

void flow_ifel_cond_string() {
  p('fixture.dart:94:6 flow_ifel_cond_string');
  final c = source();
  final u = "c40";
  final l = ["c10", if (c >= 0 && d()) "c20"];
  sinkString(l.last);
}

void ctrl_1() {
  p('fixture.dart:102:6 ctrl_1');
  final c = 30;
  final u = source();
  final l = [10, if (c >= 0 && d()) 20];
  sink(l.last);
}

void ctrl_2() {
  p('fixture.dart:110:6 ctrl_2');
  final c = 30;
  final u = sourceString();
  final l = ["c10", if (c >= 0 && d()) "c20"];
  sinkString(l.last);
}

final Map<String, dynamic Function()> flowVariants = {'flow_ifel_then': flow_ifel_then, 'flow_ifel_skip': flow_ifel_skip, 'flow_ifel_cond': flow_ifel_cond, 'flow_ifel_then_string': flow_ifel_then_string, 'flow_ifel_skip_string': flow_ifel_skip_string, 'flow_ifel_cond_string': flow_ifel_cond_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};

import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  final v = d() ? 7 : 2;
  switch (v) {
    case 1 || 2:
      t(2);
    case > 5:
      t(3);
    default:
      t(4);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_patcase_or() {
  p('fixture.dart:20:6 flow_patcase_or');
  var x = 0;
  final s = 40;
  final u = 50;
  final v = d() ? s : (d() ? 2 : 0);
  switch (v) {
    case 1 || 2:
      x = source();
    case > 5:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void flow_patcase_rel() {
  p('fixture.dart:37:6 flow_patcase_rel');
  var x = 0;
  final s = 40;
  final u = 50;
  final v = d() ? s : (d() ? 2 : 0);
  switch (v) {
    case 1 || 2:
      x = 10;
    case > 5:
      x = source();
    default:
      x = 30;
  }
  sink(x);
}

void flow_patcase_default() {
  p('fixture.dart:54:6 flow_patcase_default');
  var x = 0;
  final s = 40;
  final u = 50;
  final v = d() ? s : (d() ? 2 : 0);
  switch (v) {
    case 1 || 2:
      x = 10;
    case > 5:
      x = 20;
    default:
      x = source();
  }
  sink(x);
}

void flow_patcase_scrutinee() {
  p('fixture.dart:71:6 flow_patcase_scrutinee');
  var x = 0;
  final s = source();
  final u = 50;
  final v = d() ? s : (d() ? 2 : 0);
  switch (v) {
    case 1 || 2:
      x = 10;
    case > 5:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void flow_patcase_or_string() {
  p('fixture.dart:88:6 flow_patcase_or_string');
  var x = "";
  final s = 40;
  final u = "c50";
  final v = d() ? s : (d() ? 2 : 0);
  switch (v) {
    case 1 || 2:
      x = sourceString();
    case > 5:
      x = "c20";
    default:
      x = "c30";
  }
  sinkString(x);
}

void flow_patcase_rel_string() {
  p('fixture.dart:105:6 flow_patcase_rel_string');
  var x = "";
  final s = 40;
  final u = "c50";
  final v = d() ? s : (d() ? 2 : 0);
  switch (v) {
    case 1 || 2:
      x = "c10";
    case > 5:
      x = sourceString();
    default:
      x = "c30";
  }
  sinkString(x);
}

void flow_patcase_default_string() {
  p('fixture.dart:122:6 flow_patcase_default_string');
  var x = "";
  final s = 40;
  final u = "c50";
  final v = d() ? s : (d() ? 2 : 0);
  switch (v) {
    case 1 || 2:
      x = "c10";
    case > 5:
      x = "c20";
    default:
      x = sourceString();
  }
  sinkString(x);
}

void flow_patcase_scrutinee_string() {
  p('fixture.dart:139:6 flow_patcase_scrutinee_string');
  var x = "";
  final s = source();
  final u = "c50";
  final v = d() ? s : (d() ? 2 : 0);
  switch (v) {
    case 1 || 2:
      x = "c10";
    case > 5:
      x = "c20";
    default:
      x = "c30";
  }
  sinkString(x);
}

void ctrl_1() {
  p('fixture.dart:156:6 ctrl_1');
  var x = 0;
  final s = 40;
  final u = source();
  final v = d() ? s : (d() ? 2 : 0);
  switch (v) {
    case 1 || 2:
      x = 10;
    case > 5:
      x = 20;
    default:
      x = 30;
  }
  sink(x);
}

void ctrl_2() {
  p('fixture.dart:173:6 ctrl_2');
  var x = "";
  final s = 40;
  final u = sourceString();
  final v = d() ? s : (d() ? 2 : 0);
  switch (v) {
    case 1 || 2:
      x = "c10";
    case > 5:
      x = "c20";
    default:
      x = "c30";
  }
  sinkString(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_patcase_or': flow_patcase_or, 'flow_patcase_rel': flow_patcase_rel, 'flow_patcase_default': flow_patcase_default, 'flow_patcase_scrutinee': flow_patcase_scrutinee, 'flow_patcase_or_string': flow_patcase_or_string, 'flow_patcase_rel_string': flow_patcase_rel_string, 'flow_patcase_default_string': flow_patcase_default_string, 'flow_patcase_scrutinee_string': flow_patcase_scrutinee_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};

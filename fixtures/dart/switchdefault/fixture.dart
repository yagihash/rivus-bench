import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      t(2);
      break;
    default:
      t(3);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_default_case() {
  p('fixture.dart:19:6 flow_default_case');
  var x = 0;
  final u = 30;
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = source();
      break;
    default:
      x = 20;
  }
  sink(x);
}

void flow_default_default() {
  p('fixture.dart:34:6 flow_default_default');
  var x = 0;
  final u = 30;
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = 10;
      break;
    default:
      x = source();
  }
  sink(x);
}

void flow_default_case_string() {
  p('fixture.dart:49:6 flow_default_case_string');
  var x = "";
  final u = "c30";
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = sourceString();
      break;
    default:
      x = "c20";
  }
  sinkString(x);
}

void flow_default_default_string() {
  p('fixture.dart:64:6 flow_default_default_string');
  var x = "";
  final u = "c30";
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = "c10";
      break;
    default:
      x = sourceString();
  }
  sinkString(x);
}

void ctrl_1() {
  p('fixture.dart:79:6 ctrl_1');
  var x = 0;
  final u = source();
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = 10;
      break;
    default:
      x = 20;
  }
  sink(x);
}

void ctrl_2() {
  p('fixture.dart:94:6 ctrl_2');
  var x = "";
  final u = sourceString();
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = "c10";
      break;
    default:
      x = "c20";
  }
  sinkString(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_default_case': flow_default_case, 'flow_default_default': flow_default_default, 'flow_default_case_string': flow_default_case_string, 'flow_default_default_string': flow_default_default_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};

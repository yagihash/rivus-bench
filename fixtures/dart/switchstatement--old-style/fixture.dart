import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // Old-style cases: an empty case falls into the next one, the others end with break.
  final k = d() ? 1 : (d() ? 2 : 3);
  switch (k) {
    case 1:
    case 2:
      t(2);
      break;
    case 3:
      t(3);
      break;
    default:
      t(4);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_old_case12() {
  p('fixture.dart:24:6 flow_old_case12');
  var x = 0;
  final s = 40 & 3;
  final u = 50;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = source();
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  sink(x);
}

void flow_old_case3() {
  p('fixture.dart:44:6 flow_old_case3');
  var x = 0;
  final s = 40 & 3;
  final u = 50;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = 10;
      break;
    case 3:
      x = source();
      break;
    default:
      x = 30;
  }
  sink(x);
}

void flow_old_default() {
  p('fixture.dart:64:6 flow_old_default');
  var x = 0;
  final s = 40 & 3;
  final u = 50;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = 10;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = source();
  }
  sink(x);
}

void flow_old_scrutinee() {
  p('fixture.dart:84:6 flow_old_scrutinee');
  var x = 0;
  final s = source() & 3;
  final u = 50;
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = 10;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  sink(x);
}

void flow_old_case12_string() {
  p('fixture.dart:104:6 flow_old_case12_string');
  var x = "";
  final s = 40 & 3;
  final u = "c50";
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = sourceString();
      break;
    case 3:
      x = "c20";
      break;
    default:
      x = "c30";
  }
  sinkString(x);
}

void flow_old_case3_string() {
  p('fixture.dart:124:6 flow_old_case3_string');
  var x = "";
  final s = 40 & 3;
  final u = "c50";
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = "c10";
      break;
    case 3:
      x = sourceString();
      break;
    default:
      x = "c30";
  }
  sinkString(x);
}

void flow_old_default_string() {
  p('fixture.dart:144:6 flow_old_default_string');
  var x = "";
  final s = 40 & 3;
  final u = "c50";
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = "c10";
      break;
    case 3:
      x = "c20";
      break;
    default:
      x = sourceString();
  }
  sinkString(x);
}

void flow_old_scrutinee_string() {
  p('fixture.dart:164:6 flow_old_scrutinee_string');
  var x = "";
  final s = source() & 3;
  final u = "c50";
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = "c10";
      break;
    case 3:
      x = "c20";
      break;
    default:
      x = "c30";
  }
  sinkString(x);
}

void ctrl_1() {
  p('fixture.dart:184:6 ctrl_1');
  var x = 0;
  final s = 40 & 3;
  final u = source();
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = 10;
      break;
    case 3:
      x = 20;
      break;
    default:
      x = 30;
  }
  sink(x);
}

void ctrl_2() {
  p('fixture.dart:204:6 ctrl_2');
  var x = "";
  final s = 40 & 3;
  final u = sourceString();
  final k = d() ? s : (d() ? 1 : 3);
  switch (k) {
    case 1:
    case 2:
      x = "c10";
      break;
    case 3:
      x = "c20";
      break;
    default:
      x = "c30";
  }
  sinkString(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_old_case12': flow_old_case12, 'flow_old_case3': flow_old_case3, 'flow_old_default': flow_old_default, 'flow_old_scrutinee': flow_old_scrutinee, 'flow_old_case12_string': flow_old_case12_string, 'flow_old_case3_string': flow_old_case3_string, 'flow_old_default_string': flow_old_default_string, 'flow_old_scrutinee_string': flow_old_scrutinee_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};

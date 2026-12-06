import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      t(2);
      break;
    case 2:
      t(3);
      break;
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_case_one() {
  p('fixture.dart:20:6 flow_case_one');
  var x = 0;
  final u = 30;
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = source();
      break;
    case 2:
      x = 20;
      break;
  }
  sink(x);
}

void flow_case_two() {
  p('fixture.dart:36:6 flow_case_two');
  var x = 0;
  final u = 30;
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = 10;
      break;
    case 2:
      x = source();
      break;
  }
  sink(x);
}

void flow_case_one_string() {
  p('fixture.dart:52:6 flow_case_one_string');
  var x = "";
  final u = "c30";
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = sourceString();
      break;
    case 2:
      x = "c20";
      break;
  }
  sinkString(x);
}

void flow_case_two_string() {
  p('fixture.dart:68:6 flow_case_two_string');
  var x = "";
  final u = "c30";
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = "c10";
      break;
    case 2:
      x = sourceString();
      break;
  }
  sinkString(x);
}

void ctrl_1() {
  p('fixture.dart:84:6 ctrl_1');
  var x = 0;
  final u = source();
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = 10;
      break;
    case 2:
      x = 20;
      break;
  }
  sink(x);
}

void ctrl_2() {
  p('fixture.dart:100:6 ctrl_2');
  var x = "";
  final u = sourceString();
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      x = "c10";
      break;
    case 2:
      x = "c20";
      break;
  }
  sinkString(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_case_one': flow_case_one, 'flow_case_two': flow_case_two, 'flow_case_one_string': flow_case_one_string, 'flow_case_two_string': flow_case_two_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};

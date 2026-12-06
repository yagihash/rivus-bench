import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  for (var x in [1, 2]) {
    t(2);
    if (d()) {
      t(3);
    }
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_forin_first() {
  p('fixture.dart:17:6 flow_forin_first');
  final c = 30;
  final u = 40;
  var x = 0;
  for (final e in [source(), 20]) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

void flow_forin_second() {
  p('fixture.dart:31:6 flow_forin_second');
  final c = 30;
  final u = 40;
  var x = 0;
  for (final e in [10, source()]) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

void flow_forin_cond() {
  p('fixture.dart:45:6 flow_forin_cond');
  final c = source();
  final u = 40;
  var x = 0;
  for (final e in [10, 20]) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

void flow_forin_first_string() {
  p('fixture.dart:59:6 flow_forin_first_string');
  final c = 30;
  final u = "c40";
  var x = "";
  for (final e in [sourceString(), "c20"]) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}

void flow_forin_second_string() {
  p('fixture.dart:73:6 flow_forin_second_string');
  final c = 30;
  final u = "c40";
  var x = "";
  for (final e in ["c10", sourceString()]) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}

void flow_forin_cond_string() {
  p('fixture.dart:87:6 flow_forin_cond_string');
  final c = source();
  final u = "c40";
  var x = "";
  for (final e in ["c10", "c20"]) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}

void ctrl_1() {
  p('fixture.dart:101:6 ctrl_1');
  final c = 30;
  final u = source();
  var x = 0;
  for (final e in [10, 20]) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sink(x);
}

void ctrl_2() {
  p('fixture.dart:115:6 ctrl_2');
  final c = 30;
  final u = sourceString();
  var x = "";
  for (final e in ["c10", "c20"]) {
    x = e;
    if (c >= 0 && d()) {
      break;
    }
  }
  sinkString(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_forin_first': flow_forin_first, 'flow_forin_second': flow_forin_second, 'flow_forin_cond': flow_forin_cond, 'flow_forin_first_string': flow_forin_first_string, 'flow_forin_second_string': flow_forin_second_string, 'flow_forin_cond_string': flow_forin_cond_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};

import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // A record pattern declares the two variables of the loop.
  for (var (i, j) = (0, 3); i < j && d(); i++, j--) {
    t(2);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_forpat_first() {
  p('fixture.dart:15:6 flow_forpat_first');
  var x = 30;
  final a = source();
  final b = 20;
  final c = 40;
  final u = 50;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

void flow_forpat_second() {
  p('fixture.dart:29:6 flow_forpat_second');
  var x = 30;
  final a = 10;
  final b = source();
  final c = 40;
  final u = 50;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

void flow_forpat_skip() {
  p('fixture.dart:43:6 flow_forpat_skip');
  var x = source();
  final a = 10;
  final b = 20;
  final c = 40;
  final u = 50;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

void flow_forpat_cond() {
  p('fixture.dart:57:6 flow_forpat_cond');
  var x = 30;
  final a = 10;
  final b = 20;
  final c = source();
  final u = 50;
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

void flow_forpat_first_string() {
  p('fixture.dart:71:6 flow_forpat_first_string');
  var x = "c30";
  final a = sourceString();
  final b = "c20";
  final c = 40;
  final u = "c50";
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sinkString(x);
}

void flow_forpat_second_string() {
  p('fixture.dart:85:6 flow_forpat_second_string');
  var x = "c30";
  final a = "c10";
  final b = sourceString();
  final c = 40;
  final u = "c50";
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sinkString(x);
}

void flow_forpat_skip_string() {
  p('fixture.dart:99:6 flow_forpat_skip_string');
  var x = sourceString();
  final a = "c10";
  final b = "c20";
  final c = 40;
  final u = "c50";
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sinkString(x);
}

void flow_forpat_cond_string() {
  p('fixture.dart:113:6 flow_forpat_cond_string');
  var x = "c30";
  final a = "c10";
  final b = "c20";
  final c = source();
  final u = "c50";
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sinkString(x);
}

void ctrl_1() {
  p('fixture.dart:127:6 ctrl_1');
  var x = 30;
  final a = 10;
  final b = 20;
  final c = 40;
  final u = source();
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sink(x);
}

void ctrl_2() {
  p('fixture.dart:141:6 ctrl_2');
  var x = "c30";
  final a = "c10";
  final b = "c20";
  final c = 40;
  final u = sourceString();
  for (var (i, j) = (a, b); c >= 0 && d(); ) {
    x = d() ? i : j;
    break;
  }
  sinkString(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_forpat_first': flow_forpat_first, 'flow_forpat_second': flow_forpat_second, 'flow_forpat_skip': flow_forpat_skip, 'flow_forpat_cond': flow_forpat_cond, 'flow_forpat_first_string': flow_forpat_first_string, 'flow_forpat_second_string': flow_forpat_second_string, 'flow_forpat_skip_string': flow_forpat_skip_string, 'flow_forpat_cond_string': flow_forpat_cond_string, 'ctrl_1': ctrl_1, 'ctrl_2': ctrl_2};

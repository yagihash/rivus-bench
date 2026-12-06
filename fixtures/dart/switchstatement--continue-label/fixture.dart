import 'package:rivus_bench_rt/rt.dart';

void fixture() {
  p('fixture.dart:3:6 fixture');
  t(1);
  // Trap: continue with a label inside a switch jumps to the labeled case, not to a loop.
  final k = d() ? 1 : 2;
  switch (k) {
    case 1:
      t(2);
      if (d()) {
        t(3);
        continue next;
      }
      t(4);
    next:
    case 2:
      t(5);
    default:
      t(6);
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_cont_case1() {
  p('fixture.dart:27:6 flow_cont_case1');
  var x = 0;
  final c = 30;
  final u = 40;
  final k = 1;
  switch (k) {
    case 1:
      x = source();
      if (c >= 0 && d()) {
        continue next;
      }
      break;
    next:
    case 2:
      x = 20;
  }
  sink(x);
}

void flow_cont_case2() {
  p('fixture.dart:47:6 flow_cont_case2');
  var x = 0;
  final c = 30;
  final u = 40;
  final k = 1;
  switch (k) {
    case 1:
      x = 10;
      if (c >= 0 && d()) {
        continue next;
      }
      break;
    next:
    case 2:
      x = source();
  }
  sink(x);
}

void flow_cont_cond() {
  p('fixture.dart:67:6 flow_cont_cond');
  var x = 0;
  final c = source();
  final u = 40;
  final k = 1;
  switch (k) {
    case 1:
      x = 10;
      if (c >= 0 && d()) {
        continue next;
      }
      break;
    next:
    case 2:
      x = 20;
  }
  sink(x);
}

void ctrl_1() {
  p('fixture.dart:87:6 ctrl_1');
  var x = 0;
  final c = 30;
  final u = source();
  final k = 1;
  switch (k) {
    case 1:
      x = 10;
      if (c >= 0 && d()) {
        continue next;
      }
      break;
    next:
    case 2:
      x = 20;
  }
  sink(x);
}

final Map<String, dynamic Function()> flowVariants = {'flow_cont_case1': flow_cont_case1, 'flow_cont_case2': flow_cont_case2, 'flow_cont_cond': flow_cont_cond, 'ctrl_1': ctrl_1};

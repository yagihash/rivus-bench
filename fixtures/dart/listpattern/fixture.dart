import '../../../harness/rt/dart/rt.dart';

void fixture() {
  final $a = p('fixture.dart:3:6 fixture'); try {
  t(1);
  // The length decides: [x, y] needs exactly two elements, the rest element takes any number.
  final l = d() ? [1, 2] : [1, 2, 3];
  if (l case [var x, var y]) {
    t(2);
  } else if (l case [var x, ...var rest]) {
    if (rest.length > 1) {
      t(3);
    }
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_listpat_second() {
  final $a = p('fixture.dart:20:6 flow_listpat_second'); try {
  final l = [10, source()];
  final u = 30;
  if (l case [_, var x]) {
    sink(x);
  }
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:29:6 ctrl_1'); try {
  final l = [10, 20];
  final u = source();
  if (l case [_, var x]) {
    sink(x);
  }
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_listpat_second': flow_listpat_second, 'ctrl_1': ctrl_1};

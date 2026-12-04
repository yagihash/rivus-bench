import '../../../harness/rt/dart/rt.dart';

void fixture() {
  final $a = p('fixture.dart:3:6 fixture'); try {
  t(1);
  for (var (a, b) in [(1, 2), (3, 4)]) {
    t(2);
    if (d()) {
      t(3);
    }
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_foreachpat_second() {
  final $a = p('fixture.dart:17:6 flow_foreachpat_second'); try {
  final l = [(10, source())];
  final u = 30;
  for (var (a, b) in l) {
    sink(b);
  }
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:26:6 ctrl_1'); try {
  final l = [(10, 20)];
  final u = source();
  for (var (a, b) in l) {
    sink(b);
  }
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_foreachpat_second': flow_foreachpat_second, 'ctrl_1': ctrl_1};

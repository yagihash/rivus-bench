import '../../../harness/rt/dart/rt.dart';

// The operator rows on int, bool and nullable values. The operator is ++ (the
// lexeme of the row's variant); the template only tells the operator classes apart.
class Box {
  int f = 0;
}

void fixture() {
  final $a = p('fixture.dart:9:6 fixture'); try {
  t(1);
  var n = d() ? 6 : 3;
  final m = n++;
  t(2);
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_old_value() {
  final $a = p('fixture.dart:20:6 flow_old_value'); try {
  final u = 20;
  var n = source();
  final x = n++;
  sink(x);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:28:6 ctrl_1'); try {
  final u = source();
  var n = 10;
  final x = n++;
  sink(x);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_old_value': flow_old_value, 'ctrl_1': ctrl_1};

import '../../../harness/rt/dart/rt.dart';

// Each mark of a literal is made by its own helper mN(), so that it has its own line.
// Elements and fields are evaluated in the order they are written.
void fixture() {
  final $a = p('fixture.dart:5:6 fixture'); try {
  t(1);
  // `...` needs a list, `...?` takes a null and adds nothing; the operand is evaluated either way.
  final l = [
    m2(),
    ...ls3(),
    ...?ln4(),
    m5(),
  ];
  t(10 + l.length);
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

int m2() {
  final $a = p('fixture.dart:19:5 m2'); try {
  t(2);
  return 2;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

int m5() {
  final $a = p('fixture.dart:25:5 m5'); try {
  t(5);
  return 5;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

List<int> ls3() {
  final $a = p('fixture.dart:31:11 ls3'); try {
  t(3);
  return [30, 31];
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

List<int>? ln4() {
  final $a = p('fixture.dart:37:12 ln4'); try {
  t(4);
  return d() ? null : [40];
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_spread_all() {
  final $a = p('fixture.dart:45:6 flow_spread_all'); try {
  final a = [source()];
  final b = [20];
  final u = 30;
  final l = [...a, ...?b];
  sink(l[0] + l[1]);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void flow_spread_aware() {
  final $a = p('fixture.dart:54:6 flow_spread_aware'); try {
  final a = [10];
  final b = [source()];
  final u = 30;
  final l = [...a, ...?b];
  sink(l[0] + l[1]);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:63:6 ctrl_1'); try {
  final a = [10];
  final b = [20];
  final u = source();
  final l = [...a, ...?b];
  sink(l[0] + l[1]);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_spread_all': flow_spread_all, 'flow_spread_aware': flow_spread_aware, 'ctrl_1': ctrl_1};

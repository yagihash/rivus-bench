import '../../../harness/rt/dart/rt.dart';

// Each mark of a literal is made by its own helper mN(), so that it has its own line.
// Elements and fields are evaluated in the order they are written.
void fixture() {
  final $a = p('fixture.dart:5:6 fixture'); try {
  t(1);
  final l = [
    m2(),
    if (d())
      m3(),
    if (d())
      m4()
    else
      m5(),
    m6(),
  ];
  t(10 + l.length);
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

int m2() {
  final $a = p('fixture.dart:22:5 m2'); try {
  t(2);
  return 2;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

int m3() {
  final $a = p('fixture.dart:28:5 m3'); try {
  t(3);
  return 3;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

int m4() {
  final $a = p('fixture.dart:34:5 m4'); try {
  t(4);
  return 4;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

int m5() {
  final $a = p('fixture.dart:40:5 m5'); try {
  t(5);
  return 5;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

int m6() {
  final $a = p('fixture.dart:46:5 m6'); try {
  t(6);
  return 6;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_ifel_then() {
  final $a = p('fixture.dart:54:6 flow_ifel_then'); try {
  final c = 30;
  final u = 40;
  final l = [10, if (c >= 0 && d()) source()];
  sink(l.last);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void flow_ifel_skip() {
  final $a = p('fixture.dart:62:6 flow_ifel_skip'); try {
  final c = 30;
  final u = 40;
  final l = [source(), if (c >= 0 && d()) 20];
  sink(l.last);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void flow_ifel_cond() {
  final $a = p('fixture.dart:70:6 flow_ifel_cond'); try {
  final c = source();
  final u = 40;
  final l = [10, if (c >= 0 && d()) 20];
  sink(l.last);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:78:6 ctrl_1'); try {
  final c = 30;
  final u = source();
  final l = [10, if (c >= 0 && d()) 20];
  sink(l.last);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_ifel_then': flow_ifel_then, 'flow_ifel_skip': flow_ifel_skip, 'flow_ifel_cond': flow_ifel_cond, 'ctrl_1': ctrl_1};

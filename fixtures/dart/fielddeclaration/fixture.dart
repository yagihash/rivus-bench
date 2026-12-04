import '../../../harness/rt/dart/rt.dart';

int init() {
  final $a = p('fixture.dart:3:5 init'); try {
  t(2);
  return 5;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// Instance field initializers run, in order, each time an object is made.
class A {
  int a = init();
  int b = 7;
  static int s = init();
  late int l = init();
}

void fixture() {
  final $a = p('fixture.dart:17:6 fixture'); try {
  t(1);
  final a = A();
  if (d()) {
    final x = a.l;
  }
  final b = A();
  t(10 + a.b + A.s);
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Cell {
  int v = 0;
}

void flow_field_write_read() {
  final $a = p('fixture.dart:35:6 flow_field_write_read'); try {
  final a = source();
  final u = 20;
  final c = Cell();
  c.v = a;
  final r = c.v;
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:45:6 ctrl_1'); try {
  final a = 10;
  final u = source();
  final c = Cell();
  c.v = a;
  final r = c.v;
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_field_write_read': flow_field_write_read, 'ctrl_1': ctrl_1};

import '../../../harness/rt/dart/rt.dart';

int init() {
  p('fixture.dart:3:5 init');
  t(2);
  return 5;
}

// Instance field initializers run, in order, each time an object is made.
class A {
  int a = init();
  int b = 7;
  static int s = init();
  late int l = init();
}

void fixture() {
  p('fixture.dart:17:6 fixture');
  t(1);
  final a = A();
  if (d()) {
    final x = a.l;
  }
  final b = A();
  t(10 + a.b + A.s);
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

class Cell {
  int v = 0;
}

void flow_field_write_read() {
  p('fixture.dart:35:6 flow_field_write_read');
  final a = source();
  final u = 20;
  final c = Cell();
  c.v = a;
  final r = c.v;
  sink(r);
}

void ctrl_1() {
  p('fixture.dart:45:6 ctrl_1');
  final a = 10;
  final u = source();
  final c = Cell();
  c.v = a;
  final r = c.v;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_field_write_read': flow_field_write_read, 'ctrl_1': ctrl_1};

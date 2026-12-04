import '../../../harness/rt/dart/rt.dart';

// A field formal parameter sets its field before the initializer list runs, so an entry
// of the list can read it. A default value is a constant, so nothing runs for it.
class Ff {
  final int a;
  final int b;

  Ff([this.a = 7])
      : b = a + m3() {
    p('fixture.dart:9:3 Ff');
    t(4);
  }

  Ff.dflt([this.a = 8])
      : b = m2() {
    p('fixture.dart:15:6 Ff.dflt');
    t(5);
  }
}

void fixture() {
  p('fixture.dart:22:6 fixture');
  t(1);
  var o = Ff(1);
  if (d()) {
    o = Ff.dflt();
  }
  t(9);
}

int m2() {
  p('fixture.dart:32:5 m2');
  t(2);
  return 2;
}

int m3() {
  p('fixture.dart:38:5 m3');
  t(3);
  return 3;
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_formal_arg_field() {
  p('fixture.dart:46:6 flow_formal_arg_field');
  final a = source();
  final u = 20;
  final r = Ff(a).a;
  sink(r);
}

void ctrl_1() {
  p('fixture.dart:54:6 ctrl_1');
  final a = 10;
  final u = source();
  final r = Ff(a).a;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_formal_arg_field': flow_formal_arg_field, 'ctrl_1': ctrl_1};

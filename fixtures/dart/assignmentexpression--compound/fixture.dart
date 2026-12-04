import '../../../harness/rt/dart/rt.dart';

// A class whose members are reached through every form of member access: the getter, the
// setter, the operators and call() are called by the runtime, not written as calls.
class Box {
  int _v = 1;
  Box? next;

  Box();

  int get v {
    p('fixture.dart:11:11 Box.v');
    t(2);
    return _v;
  }

  set v(int x) {
    p('fixture.dart:17:7 Box.v');
    t(3);
    _v = x;
  }

  int get w => _v + 1; // @p 15-21 fixture.dart:23:11 Box.w

  static int get sg {
    p('fixture.dart:25:18 Box.sg');
    t(4);
    return 7;
  }

  int m(int a) {
    p('fixture.dart:31:7 Box.m');
    t(5);
    return a;
  }

  Box operator +(int by) {
    p('fixture.dart:37:16 Box.+');
    t(6);
    return Box().._v = _v + by;
  }

  int operator [](int i) {
    p('fixture.dart:43:16 Box.[]');
    t(7);
    return _v + i;
  }

  void operator []=(int i, int x) {
    p('fixture.dart:49:17 Box.[]=');
    t(8);
    _v = x;
  }

  int call(int x) {
    p('fixture.dart:55:7 Box.call');
    t(10);
    return x + _v;
  }
}

Box mk() {
  p('fixture.dart:62:5 mk');
  t(11);
  return Box();
}

int arg() {
  p('fixture.dart:68:5 arg');
  t(12);
  return 1;
}

void fixture() {
  p('fixture.dart:74:6 fixture');
  t(1);
  // x += 1 on an object calls its operator + and assigns the result.
  var b = mk();
  final a = arg();
  b += a;
  if (d()) {
    b += 2;
  }
  t(9);
}

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_operator_arg() {
  p('fixture.dart:89:6 flow_operator_arg');
  final a = source();
  final u = 30;
  var b = mk();
  b.v = 20;
  b += a;
  final r = b.v;
  sink(r);
}

void flow_operator_self() {
  p('fixture.dart:100:6 flow_operator_self');
  final a = 10;
  final u = 30;
  var b = mk();
  b.v = source();
  b += a;
  final r = b.v;
  sink(r);
}

void ctrl_1() {
  p('fixture.dart:111:6 ctrl_1');
  final a = 10;
  final u = source();
  var b = mk();
  b.v = 20;
  b += a;
  final r = b.v;
  sink(r);
}

final Map<String, dynamic Function()> flowVariants = {'flow_operator_arg': flow_operator_arg, 'flow_operator_self': flow_operator_self, 'ctrl_1': ctrl_1};

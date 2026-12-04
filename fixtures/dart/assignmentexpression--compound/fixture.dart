import '../../../harness/rt/dart/rt.dart';

// A class whose members are reached through every form of member access: the getter, the
// setter, the operators and call() are called by the runtime, not written as calls.
class Box {
  int _v = 1;
  Box? next;

  Box();

  int get v {
    final $a = p('fixture.dart:11:11 Box.v'); try {
    t(2);
    return _v;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  set v(int x) {
    final $a = p('fixture.dart:17:7 Box.v'); try {
    t(3);
    _v = x;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  int get w => px(p('fixture.dart:23:11 Box.w'), () => _v + 1);

  static int get sg {
    final $a = p('fixture.dart:25:18 Box.sg'); try {
    t(4);
    return 7;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  int m(int a) {
    final $a = p('fixture.dart:31:7 Box.m'); try {
    t(5);
    return a;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  Box operator +(int by) {
    final $a = p('fixture.dart:37:16 Box.+'); try {
    t(6);
    return Box().._v = _v + by;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  int operator [](int i) {
    final $a = p('fixture.dart:43:16 Box.[]'); try {
    t(7);
    return _v + i;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  void operator []=(int i, int x) {
    final $a = p('fixture.dart:49:17 Box.[]='); try {
    t(8);
    _v = x;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  int call(int x) {
    final $a = p('fixture.dart:55:7 Box.call'); try {
    t(10);
    return x + _v;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

Box mk() {
  final $a = p('fixture.dart:62:5 mk'); try {
  t(11);
  return Box();
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

int arg() {
  final $a = p('fixture.dart:68:5 arg'); try {
  t(12);
  return 1;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void fixture() {
  final $a = p('fixture.dart:74:6 fixture'); try {
  t(1);
  // x += 1 on an object calls its operator + and assigns the result.
  var b = mk();
  final a = arg();
  b += a;
  if (d()) {
    b += 2;
  }
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_operator_arg() {
  final $a = p('fixture.dart:89:6 flow_operator_arg'); try {
  final a = source();
  final u = 30;
  var b = mk();
  b.v = 20;
  b += a;
  final r = b.v;
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void flow_operator_self() {
  final $a = p('fixture.dart:100:6 flow_operator_self'); try {
  final a = 10;
  final u = 30;
  var b = mk();
  b.v = source();
  b += a;
  final r = b.v;
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:111:6 ctrl_1'); try {
  final a = 10;
  final u = source();
  var b = mk();
  b.v = 20;
  b += a;
  final r = b.v;
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_operator_arg': flow_operator_arg, 'flow_operator_self': flow_operator_self, 'ctrl_1': ctrl_1};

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
  // [] reads and []= writes call the operators; a compound assignment calls both; ?[] skips on null.
  final b = mk();
  final i = d() ? 1 : 0;
  final x = b[i];
  final a = arg();
  b[i] = a;
  if (d()) {
    b[i] += 1;
  }
  final Box? n = d() ? b : null;
  final y = n?[a];
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_store_load() {
  final $a = p('fixture.dart:93:6 flow_store_load'); try {
  final a = source();
  final u = 20;
  final b = mk();
  b[0] = a;
  final r = b[1];
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:103:6 ctrl_1'); try {
  final a = 10;
  final u = source();
  final b = mk();
  b[0] = a;
  final r = b[1];
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_store_load': flow_store_load, 'ctrl_1': ctrl_1};

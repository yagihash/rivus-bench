import '../../../harness/rt/dart/rt.dart';

enum Level { low, high }

class Cfg {
  final int n;

  Cfg(this.n) {
    final $a = p('fixture.dart:8:3 Cfg.new'); try {
    t(2);
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  Cfg.named(this.n) {
    final $a = p('fixture.dart:13:7 Cfg.named'); try {
    t(3);
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  static Cfg make(int n) {
    final $a = p('fixture.dart:18:14 Cfg.make'); try {
    t(4);
    return Cfg(n);
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  static Cfg get std {
    final $a = p('fixture.dart:24:18 Cfg.std'); try {
    t(5);
    return Cfg(0);
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

int pick(Level l) {
  final $a = p('fixture.dart:31:5 pick'); try {
  if (l == Level.high) {
    t(6);
  } else {
    t(7);
  }
  return 0;
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void fixture() {
  final $a = p('fixture.dart:41:6 fixture'); try {
  t(1);
  // .std is the static getter Cfg.std; .high is an enum value, read without a call.
  final Cfg a = d() ? .std : Cfg(1);
  pick(.high);
  pick(.low);
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

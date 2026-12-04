import '../../../harness/rt/dart/rt.dart';

class Box {
  int v = 1;

  // An instance getter wins over an extension member of the same name.
  int get twice {
    final $a = p('fixture.dart:7:11 Box.twice'); try {
    t(2);
    return v * 2;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

extension BoxExt on Box {
  int get twice {
    final $a = p('fixture.dart:15:11 BoxExt.twice'); try {
    t(3);
    return v * 3;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  int thrice() {
    final $a = p('fixture.dart:21:7 BoxExt.thrice'); try {
    t(4);
    return v * 3;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  int add(int by) {
    final $a = p('fixture.dart:27:7 BoxExt.add'); try {
    return v + by;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

  int get plusOne => px(p('fixture.dart:32:11 BoxExt.plusOne'), () => v + 1);
}

class Sub extends Box {}

// The on type decides which extension member a call reaches: the static type of the receiver.
extension SubExt on Sub {
  int thrice() {
    final $a = p('fixture.dart:39:7 SubExt.thrice'); try {
    t(6);
    return v * 30;
  } catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }
}

void fixture() {
  final $a = p('fixture.dart:46:6 fixture'); try {
  t(1);
  final b = Box();
  // The override names the extension, so its twice is read, not the class's.
  final x = BoxExt(b).twice;
  final y = BoxExt(b).plusOne;
  final w = b.add(2);
  // Same member name on two on types: the static type of the receiver picks the extension.
  final Sub s = Sub();
  final Box asBox = s;
  final p = s.thrice();
  final q = asBox.thrice();
  t(9);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

// --- value-flow variants (templates/<lang>/meaning.json) ---

void flow_extension_override_getter() {
  final $a = p('fixture.dart:64:6 flow_extension_override_getter'); try {
  final a = source();
  final u = 20;
  final b = Box();
  b.v = a;
  final r = BoxExt(b).plusOne;
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

void ctrl_1() {
  final $a = p('fixture.dart:74:6 ctrl_1'); try {
  final a = 10;
  final u = source();
  final b = Box();
  b.v = a;
  final r = BoxExt(b).plusOne;
  sink(r);
} catch (_) { pe($a, 'throw'); rethrow; } finally { pe($a, 'return'); } }

final Map<String, dynamic Function()> flowVariants = {'flow_extension_override_getter': flow_extension_override_getter, 'ctrl_1': ctrl_1};

import 'bench.dart';
import 'parts.dart';
import 'stir.dart';

class Hub {
  final List<void Function(int)> fs = [];

  void add(void Function(int) f) {
    fs.add(f);
  }

  void fire(int i, int x) {
    fs[i](x);
  }

  void swap(int a, int b) {
    final f = fs[a];
    fs[a] = fs[b];
    fs[b] = f;
  }

  void all(int x) {
    for (final f in fs) {
      f(x);
    }
  }
}

void drive() {
  final h = Hub();
  final vals = List<int>.filled(3, 0);
  final objs = List<Object?>.filled(3, null);
  load0(vals);
  build0(h, objs);
  final x = source(4);
  stir0(h, x);
  for (var m = 0; 3 * m + 1 < 3; m += 2) {
    h.swap(3 * m, 3 * m + 1);
  }
  for (var i = 2; i < 3; i += 3) {
    h.fire(i, vals[i]);
  }
  h.all(source(3));
  for (var i = 0; i < 3; i++) {
    if (i % 3 != 2) {
      h.fire(i, vals[i]);
    }
  }
  check0(objs);
}

class s_Hub {
  final List<void Function(String)> fs = [];

  void add(void Function(String) f) {
    fs.add(f);
  }

  void fire(int i, String x) {
    fs[i](x);
  }

  void swap(int a, int b) {
    final f = fs[a];
    fs[a] = fs[b];
    fs[b] = f;
  }

  void all(String x) {
    for (final f in fs) {
      f(x);
    }
  }
}

void s_drive() {
  final h = s_Hub();
  final vals = List<String>.filled(3, '');
  final objs = List<Object?>.filled(3, null);
  s_load0(vals);
  s_build0(h, objs);
  final x = sourceString(4);
  s_stir0(h, x);
  for (var m = 0; 3 * m + 1 < 3; m += 2) {
    h.swap(3 * m, 3 * m + 1);
  }
  for (var i = 2; i < 3; i += 3) {
    h.fire(i, vals[i]);
  }
  h.all(sourceString(3));
  for (var i = 0; i < 3; i++) {
    if (i % 3 != 2) {
      h.fire(i, vals[i]);
    }
  }
  s_check0(objs);
}

import '../adapterlib.dart';

class Wrap9 implements Driver {
  Driver next;
  void Function(int) log;
  int f0;
  int f1;
  int f2;
  int f3;
  int seen = 0;
  Wrap9(this.next, this.log, this.f0, this.f1, this.f2, this.f3);

  @override
  void transact(void Function(int) fn) {
    next.transact((v) {
      var acc = 0;
      acc += f1;
      acc += f2;
      acc += f3;
      seen = acc;
      log(f0);
      fn(v);
    });
  }
}

class SWrap9 implements SDriver {
  SDriver next;
  void Function(String) log;
  String f0;
  String f1;
  String f2;
  String f3;
  String seen = '';
  SWrap9(this.next, this.log, this.f0, this.f1, this.f2, this.f3);

  @override
  void transact(void Function(String) fn) {
    next.transact((v) {
      var acc = '';
      acc += f1;
      acc += f2;
      acc += f3;
      seen = acc;
      log(f0);
      fn(v);
    });
  }
}

class Wrap10 implements Driver {
  Driver next;
  int f0;
  int f1;
  int f2;
  int f3;
  int seen = 0;
  Wrap10(this.next, this.f0, this.f1, this.f2, this.f3);

  @override
  void transact(void Function(int) fn) {
    final later = <void Function()>[];
    next.transact((v) {
      var acc = 0;
      acc += f1;
      acc += f2;
      acc += f3;
      seen = acc;
      later.add(() => fn(v));
    });
    for (final f in later) {
      f();
    }
  }
}

class SWrap10 implements SDriver {
  SDriver next;
  String f0;
  String f1;
  String f2;
  String f3;
  String seen = '';
  SWrap10(this.next, this.f0, this.f1, this.f2, this.f3);

  @override
  void transact(void Function(String) fn) {
    final later = <void Function()>[];
    next.transact((v) {
      var acc = '';
      acc += f1;
      acc += f2;
      acc += f3;
      seen = acc;
      later.add(() => fn(v));
    });
    for (final f in later) {
      f();
    }
  }
}

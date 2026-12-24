import '../adapterlib.dart';

class Wrap4 implements Driver {
  Driver next;
  int f0;
  int f1;
  int f2;
  int f3;
  int seen = 0;
  Wrap4(this.next, this.f0, this.f1, this.f2, this.f3);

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

class SWrap4 implements SDriver {
  SDriver next;
  String f0;
  String f1;
  String f2;
  String f3;
  String seen = '';
  SWrap4(this.next, this.f0, this.f1, this.f2, this.f3);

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

class Wrap5 implements Driver {
  Driver next;
  int f0;
  int f1;
  int f2;
  int f3;
  int seen = 0;
  Wrap5(this.next, this.f0, this.f1, this.f2, this.f3);

  @override
  void transact(void Function(int) fn) {
    var closed = false;
    next.transact((v) {
      var acc = 0;
      acc += f1;
      acc += f2;
      acc += f3;
      seen = acc;
      if (!closed) {
        fn(v);
      }
    });
    closed = true;
  }
}

class SWrap5 implements SDriver {
  SDriver next;
  String f0;
  String f1;
  String f2;
  String f3;
  String seen = '';
  SWrap5(this.next, this.f0, this.f1, this.f2, this.f3);

  @override
  void transact(void Function(String) fn) {
    var closed = false;
    next.transact((v) {
      var acc = '';
      acc += f1;
      acc += f2;
      acc += f3;
      seen = acc;
      if (!closed) {
        fn(v);
      }
    });
    closed = true;
  }
}

class Wrap6 implements Driver {
  Driver next;
  void Function(int) log;
  int f0;
  int f1;
  int f2;
  int f3;
  int seen = 0;
  Wrap6(this.next, this.log, this.f0, this.f1, this.f2, this.f3);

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

class SWrap6 implements SDriver {
  SDriver next;
  void Function(String) log;
  String f0;
  String f1;
  String f2;
  String f3;
  String seen = '';
  SWrap6(this.next, this.log, this.f0, this.f1, this.f2, this.f3);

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

class Wrap7 implements Driver {
  Driver next;
  int f0;
  int f1;
  int f2;
  int f3;
  int seen = 0;
  Wrap7(this.next, this.f0, this.f1, this.f2, this.f3);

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

class SWrap7 implements SDriver {
  SDriver next;
  String f0;
  String f1;
  String f2;
  String f3;
  String seen = '';
  SWrap7(this.next, this.f0, this.f1, this.f2, this.f3);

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

class Wrap8 implements Driver {
  Driver next;
  int f0;
  int f1;
  int f2;
  int f3;
  int seen = 0;
  Wrap8(this.next, this.f0, this.f1, this.f2, this.f3);

  @override
  void transact(void Function(int) fn) {
    var closed = false;
    next.transact((v) {
      var acc = 0;
      acc += f1;
      acc += f2;
      acc += f3;
      seen = acc;
      if (!closed) {
        fn(v);
      }
    });
    closed = true;
  }
}

class SWrap8 implements SDriver {
  SDriver next;
  String f0;
  String f1;
  String f2;
  String f3;
  String seen = '';
  SWrap8(this.next, this.f0, this.f1, this.f2, this.f3);

  @override
  void transact(void Function(String) fn) {
    var closed = false;
    next.transact((v) {
      var acc = '';
      acc += f1;
      acc += f2;
      acc += f3;
      seen = acc;
      if (!closed) {
        fn(v);
      }
    });
    closed = true;
  }
}

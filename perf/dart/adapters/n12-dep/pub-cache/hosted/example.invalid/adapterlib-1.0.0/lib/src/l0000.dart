abstract interface class Driver {
  void transact(void Function(int) fn);
}

abstract interface class SDriver {
  void transact(void Function(String) fn);
}

class Real implements Driver {
  int f0;
  int f1;
  int f2;
  int f3;
  Real(this.f0, this.f1, this.f2, this.f3);

  @override
  void transact(void Function(int) fn) {
    fn(f0);
  }
}

class SReal implements SDriver {
  String f0;
  String f1;
  String f2;
  String f3;
  SReal(this.f0, this.f1, this.f2, this.f3);

  @override
  void transact(void Function(String) fn) {
    fn(f0);
  }
}

class Wrap0 implements Driver {
  Driver next;
  void Function(int) log;
  int f0;
  int f1;
  int f2;
  int f3;
  int seen = 0;
  Wrap0(this.next, this.log, this.f0, this.f1, this.f2, this.f3);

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

class SWrap0 implements SDriver {
  SDriver next;
  void Function(String) log;
  String f0;
  String f1;
  String f2;
  String f3;
  String seen = '';
  SWrap0(this.next, this.log, this.f0, this.f1, this.f2, this.f3);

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

class Wrap1 implements Driver {
  Driver next;
  int f0;
  int f1;
  int f2;
  int f3;
  int seen = 0;
  Wrap1(this.next, this.f0, this.f1, this.f2, this.f3);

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

class SWrap1 implements SDriver {
  SDriver next;
  String f0;
  String f1;
  String f2;
  String f3;
  String seen = '';
  SWrap1(this.next, this.f0, this.f1, this.f2, this.f3);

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

class Wrap2 implements Driver {
  Driver next;
  int f0;
  int f1;
  int f2;
  int f3;
  int seen = 0;
  Wrap2(this.next, this.f0, this.f1, this.f2, this.f3);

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

class SWrap2 implements SDriver {
  SDriver next;
  String f0;
  String f1;
  String f2;
  String f3;
  String seen = '';
  SWrap2(this.next, this.f0, this.f1, this.f2, this.f3);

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

class Wrap3 implements Driver {
  Driver next;
  void Function(int) log;
  int f0;
  int f1;
  int f2;
  int f3;
  int seen = 0;
  Wrap3(this.next, this.log, this.f0, this.f1, this.f2, this.f3);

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

class SWrap3 implements SDriver {
  SDriver next;
  void Function(String) log;
  String f0;
  String f1;
  String f2;
  String f3;
  String seen = '';
  SWrap3(this.next, this.log, this.f0, this.f1, this.f2, this.f3);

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

import 'bench.dart';

abstract class Part {
  void each(void Function(Part) f);
  int walk(int x);
}

class K0 extends Part {
  Part? left;
  Part? right;
  Part? parent;
  bool done = false;

  @override
  void each(void Function(Part) f) {
    if (left != null) {
      f(left!);
    }
    if (right != null) {
      f(right!);
    }
    if (parent != null) {
      f(parent!);
    }
  }

  @override
  int walk(int x) {
    if (done) {
      return x;
    }
    done = true;
    var r = x + source(0);
    sink(0, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<Part> parts) {
    left = parts[1];
    right = parts[2];
  }
}

class K1 extends Part {
  Part? left;
  Part? right;
  Part? parent;
  bool done = false;

  @override
  void each(void Function(Part) f) {
    if (left != null) {
      f(left!);
    }
    if (right != null) {
      f(right!);
    }
    if (parent != null) {
      f(parent!);
    }
  }

  @override
  int walk(int x) {
    if (done) {
      return x;
    }
    done = true;
    var r = x + 11;
    sink(1, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<Part> parts) {
    parent = parts[0];
  }
}

class K2 extends Part {
  Part? left;
  Part? right;
  Part? parent;
  bool done = false;
  int spare = 0;
  final int own;

  K2(this.own);

  @override
  void each(void Function(Part) f) {
    if (left != null) {
      f(left!);
    }
    if (right != null) {
      f(right!);
    }
    if (parent != null) {
      f(parent!);
    }
  }

  @override
  int walk(int x) {
    if (done) {
      return x;
    }
    done = true;
    spare = source(1);
    var r = x + 12;
    sink(2, own);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<Part> parts) {
    parent = parts[0];
  }
}

abstract class S_Part {
  void each(void Function(S_Part) f);
  String walk(String x);
}

class S_K0 extends S_Part {
  S_Part? left;
  S_Part? right;
  S_Part? parent;
  bool done = false;

  @override
  void each(void Function(S_Part) f) {
    if (left != null) {
      f(left!);
    }
    if (right != null) {
      f(right!);
    }
    if (parent != null) {
      f(parent!);
    }
  }

  @override
  String walk(String x) {
    if (done) {
      return x;
    }
    done = true;
    var r = x + sourceString(0);
    sinkString(0, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<S_Part> parts) {
    left = parts[1];
    right = parts[2];
  }
}

class S_K1 extends S_Part {
  S_Part? left;
  S_Part? right;
  S_Part? parent;
  bool done = false;

  @override
  void each(void Function(S_Part) f) {
    if (left != null) {
      f(left!);
    }
    if (right != null) {
      f(right!);
    }
    if (parent != null) {
      f(parent!);
    }
  }

  @override
  String walk(String x) {
    if (done) {
      return x;
    }
    done = true;
    var r = x + '11';
    sinkString(1, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<S_Part> parts) {
    parent = parts[0];
  }
}

class S_K2 extends S_Part {
  S_Part? left;
  S_Part? right;
  S_Part? parent;
  bool done = false;
  String spare = '';
  final String own;

  S_K2(this.own);

  @override
  void each(void Function(S_Part) f) {
    if (left != null) {
      f(left!);
    }
    if (right != null) {
      f(right!);
    }
    if (parent != null) {
      f(parent!);
    }
  }

  @override
  String walk(String x) {
    if (done) {
      return x;
    }
    done = true;
    spare = sourceString(1);
    var r = x + '12';
    sinkString(2, own);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<S_Part> parts) {
    parent = parts[0];
  }
}

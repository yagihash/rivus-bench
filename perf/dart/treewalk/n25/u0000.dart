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
    left = parts[3];
    right = parts[4];
    parent = parts[0];
  }
}

class K2 extends Part {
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
    var r = x + source(1);
    sink(2, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<Part> parts) {
    left = parts[5];
    right = parts[6];
    parent = parts[0];
  }
}

class K3 extends Part {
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
    var r = x + 13;
    sink(3, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<Part> parts) {
    left = parts[7];
    right = parts[8];
    parent = parts[1];
  }
}

class K4 extends Part {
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
    var r = x + source(2);
    sink(4, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<Part> parts) {
    left = parts[9];
    right = parts[10];
    parent = parts[1];
  }
}

class K5 extends Part {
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
    var r = x + 15;
    sink(5, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<Part> parts) {
    left = parts[11];
    right = parts[12];
    parent = parts[2];
  }
}

class K6 extends Part {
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
    var r = x + source(3);
    sink(6, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<Part> parts) {
    left = parts[13];
    right = parts[14];
    parent = parts[2];
  }
}

class K7 extends Part {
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
    var r = x + 17;
    sink(7, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<Part> parts) {
    left = parts[15];
    right = parts[16];
    parent = parts[3];
  }
}

class K8 extends Part {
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
    var r = x + source(4);
    sink(8, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<Part> parts) {
    left = parts[17];
    right = parts[18];
    parent = parts[3];
  }
}

class K9 extends Part {
  Part? left;
  Part? right;
  Part? parent;
  bool done = false;
  int spare = 0;
  final int own;

  K9(this.own);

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
    spare = source(5);
    var r = x + 19;
    sink(9, own);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<Part> parts) {
    left = parts[19];
    right = parts[20];
    parent = parts[4];
  }
}

class K10 extends Part {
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
    var r = x + source(6);
    sink(10, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<Part> parts) {
    left = parts[21];
    right = parts[22];
    parent = parts[4];
  }
}

class K11 extends Part {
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
    var r = x + 21;
    sink(11, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<Part> parts) {
    left = parts[23];
    right = parts[24];
    parent = parts[5];
  }
}

class K12 extends Part {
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
    var r = x + source(7);
    sink(12, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<Part> parts) {
    parent = parts[5];
  }
}

class K13 extends Part {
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
    var r = x + 23;
    sink(13, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<Part> parts) {
    parent = parts[6];
  }
}

class K14 extends Part {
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
    var r = x + source(8);
    sink(14, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<Part> parts) {
    parent = parts[6];
  }
}

class K15 extends Part {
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
    var r = x + 25;
    sink(15, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<Part> parts) {
    parent = parts[7];
  }
}

class K16 extends Part {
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
    var r = x + source(9);
    sink(16, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<Part> parts) {
    parent = parts[7];
  }
}

class K17 extends Part {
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
    var r = x + 27;
    sink(17, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<Part> parts) {
    parent = parts[8];
  }
}

class K18 extends Part {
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
    var r = x + source(10);
    sink(18, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<Part> parts) {
    parent = parts[8];
  }
}

class K19 extends Part {
  Part? left;
  Part? right;
  Part? parent;
  bool done = false;
  int spare = 0;
  final int own;

  K19(this.own);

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
    spare = source(11);
    var r = x + 29;
    sink(19, own);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<Part> parts) {
    parent = parts[9];
  }
}

class K20 extends Part {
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
    var r = x + source(12);
    sink(20, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<Part> parts) {
    parent = parts[9];
  }
}

class K21 extends Part {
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
    var r = x + 31;
    sink(21, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<Part> parts) {
    parent = parts[10];
  }
}

class K22 extends Part {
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
    var r = x + source(13);
    sink(22, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<Part> parts) {
    parent = parts[10];
  }
}

class K23 extends Part {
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
    var r = x + 33;
    sink(23, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<Part> parts) {
    parent = parts[11];
  }
}

class K24 extends Part {
  Part? left;
  Part? right;
  Part? parent;
  bool done = false;
  int spare = 0;
  final int own;

  K24(this.own);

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
    spare = source(14);
    var r = x + 34;
    sink(24, own);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<Part> parts) {
    parent = parts[11];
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
    left = parts[3];
    right = parts[4];
    parent = parts[0];
  }
}

class S_K2 extends S_Part {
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
    var r = x + sourceString(1);
    sinkString(2, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<S_Part> parts) {
    left = parts[5];
    right = parts[6];
    parent = parts[0];
  }
}

class S_K3 extends S_Part {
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
    var r = x + '13';
    sinkString(3, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<S_Part> parts) {
    left = parts[7];
    right = parts[8];
    parent = parts[1];
  }
}

class S_K4 extends S_Part {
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
    var r = x + sourceString(2);
    sinkString(4, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<S_Part> parts) {
    left = parts[9];
    right = parts[10];
    parent = parts[1];
  }
}

class S_K5 extends S_Part {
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
    var r = x + '15';
    sinkString(5, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<S_Part> parts) {
    left = parts[11];
    right = parts[12];
    parent = parts[2];
  }
}

class S_K6 extends S_Part {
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
    var r = x + sourceString(3);
    sinkString(6, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<S_Part> parts) {
    left = parts[13];
    right = parts[14];
    parent = parts[2];
  }
}

class S_K7 extends S_Part {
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
    var r = x + '17';
    sinkString(7, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<S_Part> parts) {
    left = parts[15];
    right = parts[16];
    parent = parts[3];
  }
}

class S_K8 extends S_Part {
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
    var r = x + sourceString(4);
    sinkString(8, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<S_Part> parts) {
    left = parts[17];
    right = parts[18];
    parent = parts[3];
  }
}

class S_K9 extends S_Part {
  S_Part? left;
  S_Part? right;
  S_Part? parent;
  bool done = false;
  String spare = '';
  final String own;

  S_K9(this.own);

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
    spare = sourceString(5);
    var r = x + '19';
    sinkString(9, own);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<S_Part> parts) {
    left = parts[19];
    right = parts[20];
    parent = parts[4];
  }
}

class S_K10 extends S_Part {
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
    var r = x + sourceString(6);
    sinkString(10, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<S_Part> parts) {
    left = parts[21];
    right = parts[22];
    parent = parts[4];
  }
}

class S_K11 extends S_Part {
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
    var r = x + '21';
    sinkString(11, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<S_Part> parts) {
    left = parts[23];
    right = parts[24];
    parent = parts[5];
  }
}

class S_K12 extends S_Part {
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
    var r = x + sourceString(7);
    sinkString(12, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<S_Part> parts) {
    parent = parts[5];
  }
}

class S_K13 extends S_Part {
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
    var r = x + '23';
    sinkString(13, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<S_Part> parts) {
    parent = parts[6];
  }
}

class S_K14 extends S_Part {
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
    var r = x + sourceString(8);
    sinkString(14, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<S_Part> parts) {
    parent = parts[6];
  }
}

class S_K15 extends S_Part {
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
    var r = x + '25';
    sinkString(15, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<S_Part> parts) {
    parent = parts[7];
  }
}

class S_K16 extends S_Part {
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
    var r = x + sourceString(9);
    sinkString(16, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<S_Part> parts) {
    parent = parts[7];
  }
}

class S_K17 extends S_Part {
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
    var r = x + '27';
    sinkString(17, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<S_Part> parts) {
    parent = parts[8];
  }
}

class S_K18 extends S_Part {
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
    var r = x + sourceString(10);
    sinkString(18, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<S_Part> parts) {
    parent = parts[8];
  }
}

class S_K19 extends S_Part {
  S_Part? left;
  S_Part? right;
  S_Part? parent;
  bool done = false;
  String spare = '';
  final String own;

  S_K19(this.own);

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
    spare = sourceString(11);
    var r = x + '29';
    sinkString(19, own);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<S_Part> parts) {
    parent = parts[9];
  }
}

class S_K20 extends S_Part {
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
    var r = x + sourceString(12);
    sinkString(20, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<S_Part> parts) {
    parent = parts[9];
  }
}

class S_K21 extends S_Part {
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
    var r = x + '31';
    sinkString(21, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<S_Part> parts) {
    parent = parts[10];
  }
}

class S_K22 extends S_Part {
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
    var r = x + sourceString(13);
    sinkString(22, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<S_Part> parts) {
    parent = parts[10];
  }
}

class S_K23 extends S_Part {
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
    var r = x + '33';
    sinkString(23, r);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<S_Part> parts) {
    parent = parts[11];
  }
}

class S_K24 extends S_Part {
  S_Part? left;
  S_Part? right;
  S_Part? parent;
  bool done = false;
  String spare = '';
  final String own;

  S_K24(this.own);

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
    spare = sourceString(14);
    var r = x + '34';
    sinkString(24, own);
    each((ch) => r = ch.walk(r));
    return r;
  }

  void link(List<S_Part> parts) {
    parent = parts[11];
  }
}

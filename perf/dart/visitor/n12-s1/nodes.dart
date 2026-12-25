
abstract class Node {
  int accept(Visitor v, int x, int t);
}

abstract class Visitor {
  int visit0(N0 n, int x, int t);
  int visit1(N1 n, int x, int t);
  int visit2(N2 n, int x, int t);
  int visit3(N3 n, int x, int t);
}

class N0 extends Node {
  final Node child;
  N0(this.child);

  @override
  int accept(Visitor v, int x, int t) {
    return v.visit0(this, x, t);
  }
}

class N1 extends Node {
  final Node child;
  N1(this.child);

  @override
  int accept(Visitor v, int x, int t) {
    return v.visit1(this, x, t);
  }
}

class N2 extends Node {
  final Node child;
  N2(this.child);

  @override
  int accept(Visitor v, int x, int t) {
    return v.visit2(this, x, t);
  }
}

class N3 extends Node {
  final Node child;
  N3(this.child);

  @override
  int accept(Visitor v, int x, int t) {
    return v.visit3(this, x, t);
  }
}

class Leaf extends Node {
  @override
  int accept(Visitor v, int x, int t) {
    return x;
  }
}

abstract class S_Node {
  String accept(S_Visitor v, String x, int t);
}

abstract class S_Visitor {
  String visit0(S_N0 n, String x, int t);
  String visit1(S_N1 n, String x, int t);
  String visit2(S_N2 n, String x, int t);
  String visit3(S_N3 n, String x, int t);
}

class S_N0 extends S_Node {
  final S_Node child;
  S_N0(this.child);

  @override
  String accept(S_Visitor v, String x, int t) {
    return v.visit0(this, x, t);
  }
}

class S_N1 extends S_Node {
  final S_Node child;
  S_N1(this.child);

  @override
  String accept(S_Visitor v, String x, int t) {
    return v.visit1(this, x, t);
  }
}

class S_N2 extends S_Node {
  final S_Node child;
  S_N2(this.child);

  @override
  String accept(S_Visitor v, String x, int t) {
    return v.visit2(this, x, t);
  }
}

class S_N3 extends S_Node {
  final S_Node child;
  S_N3(this.child);

  @override
  String accept(S_Visitor v, String x, int t) {
    return v.visit3(this, x, t);
  }
}

class S_Leaf extends S_Node {
  @override
  String accept(S_Visitor v, String x, int t) {
    return x;
  }
}

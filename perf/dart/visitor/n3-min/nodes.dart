
abstract class Node {
  int accept(Visitor v, int x);
}

abstract class Visitor {
  int visit0(N0 n, int x);
  int visit1(N1 n, int x);
}

class N0 extends Node {
  final Node child;
  N0(this.child);

  @override
  int accept(Visitor v, int x) {
    return v.visit0(this, x);
  }
}

class N1 extends Node {
  final Node child;
  N1(this.child);

  @override
  int accept(Visitor v, int x) {
    return v.visit1(this, x);
  }
}

class Leaf extends Node {
  @override
  int accept(Visitor v, int x) {
    return x;
  }
}

abstract class S_Node {
  String accept(S_Visitor v, String x);
}

abstract class S_Visitor {
  String visit0(S_N0 n, String x);
  String visit1(S_N1 n, String x);
}

class S_N0 extends S_Node {
  final S_Node child;
  S_N0(this.child);

  @override
  String accept(S_Visitor v, String x) {
    return v.visit0(this, x);
  }
}

class S_N1 extends S_Node {
  final S_Node child;
  S_N1(this.child);

  @override
  String accept(S_Visitor v, String x) {
    return v.visit1(this, x);
  }
}

class S_Leaf extends S_Node {
  @override
  String accept(S_Visitor v, String x) {
    return x;
  }
}

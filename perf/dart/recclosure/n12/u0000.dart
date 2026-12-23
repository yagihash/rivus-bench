import 'bench.dart';

class Node0 {
  int a0 = 0;
  int a1 = 0;
  int a2 = 0;
  int a3 = 0;
  Node0? next;
  void Function()? later;

  int read(Node0 other, int left) {
    final a0 = this.a0;
    final a1 = this.a1;
    final a2 = this.a2;
    final a3 = this.a3;
    final nx = this.next;
    other.later = () {
      other.a0 = a0;
      other.a1 = a1;
      other.a2 = a2;
      other.a3 = a3;
      this.next = nx;
    };
    if (left > 0) {
      other.read(Node0(), left - 1);
    }
    return a0;
  }
}

void u0() {
  final k = source(0);
  final n = Node0();
  n.a0 = k;
  n.a1 = k;
  n.a2 = k;
  n.a3 = k;
  final j = source(1);
  final m = Node0();
  m.a0 = j;
  m.a1 = j;
  m.a2 = j;
  m.a3 = j;
  n.next = m;
  sink(0, n.read(n, 2));
}

class s_Node0 {
  String a0 = '';
  String a1 = '';
  String a2 = '';
  String a3 = '';
  s_Node0? next;
  void Function()? later;

  String read(s_Node0 other, int left) {
    final a0 = this.a0;
    final a1 = this.a1;
    final a2 = this.a2;
    final a3 = this.a3;
    final nx = this.next;
    other.later = () {
      other.a0 = a0;
      other.a1 = a1;
      other.a2 = a2;
      other.a3 = a3;
      this.next = nx;
    };
    if (left > 0) {
      other.read(s_Node0(), left - 1);
    }
    return a0;
  }
}

void s_u0() {
  final k = sourceString(0);
  final n = s_Node0();
  n.a0 = k;
  n.a1 = k;
  n.a2 = k;
  n.a3 = k;
  final j = sourceString(1);
  final m = s_Node0();
  m.a0 = j;
  m.a1 = j;
  m.a2 = j;
  m.a3 = j;
  n.next = m;
  sinkString(0, n.read(n, 2));
}

class Node1 {
  int a0 = 0;
  int a1 = 0;
  int a2 = 0;
  int a3 = 0;
  Node1? next;
  void Function()? later;

  int read(Node1 other, int left) {
    final a0 = this.a0;
    final a1 = this.a1;
    final a2 = this.a2;
    final a3 = this.a3;
    final nx = this.next;
    other.later = () {
      other.a0 = a0;
      other.a1 = a1;
      other.a2 = a2;
      other.a3 = a3;
      this.next = nx;
    };
    if (left > 0) {
      other.read(Node1(), left - 1);
    }
    return a0;
  }
}

void u1() {
  final k = source(2);
  final n = Node1();
  n.a0 = k;
  n.a1 = k;
  n.a2 = k;
  n.a3 = k;
  final j = source(3);
  final m = Node1();
  m.a0 = j;
  m.a1 = j;
  m.a2 = j;
  m.a3 = j;
  n.next = m;
  sink(1, n.read(n, 2));
}

class s_Node1 {
  String a0 = '';
  String a1 = '';
  String a2 = '';
  String a3 = '';
  s_Node1? next;
  void Function()? later;

  String read(s_Node1 other, int left) {
    final a0 = this.a0;
    final a1 = this.a1;
    final a2 = this.a2;
    final a3 = this.a3;
    final nx = this.next;
    other.later = () {
      other.a0 = a0;
      other.a1 = a1;
      other.a2 = a2;
      other.a3 = a3;
      this.next = nx;
    };
    if (left > 0) {
      other.read(s_Node1(), left - 1);
    }
    return a0;
  }
}

void s_u1() {
  final k = sourceString(2);
  final n = s_Node1();
  n.a0 = k;
  n.a1 = k;
  n.a2 = k;
  n.a3 = k;
  final j = sourceString(3);
  final m = s_Node1();
  m.a0 = j;
  m.a1 = j;
  m.a2 = j;
  m.a3 = j;
  n.next = m;
  sinkString(1, n.read(n, 2));
}

class Node2 {
  int a0 = 0;
  int a1 = 0;
  int a2 = 0;
  int a3 = 0;
  Node2? next;
  void Function()? later;

  int read(Node2 other, int left) {
    final a0 = this.a0;
    final a1 = this.a1;
    final a2 = this.a2;
    final a3 = this.a3;
    final nx = this.next;
    other.later = () {
      other.a0 = a0;
      other.a1 = a1;
      other.a2 = a2;
      other.a3 = a3;
      this.next = nx;
    };
    if (left > 0) {
      other.read(Node2(), left - 1);
    }
    return a0;
  }
}

void u2() {
  final k = source(4);
  final n = Node2();
  n.a0 = k;
  n.a1 = k;
  n.a2 = k;
  n.a3 = k;
  final j = source(5);
  final m = Node2();
  m.a0 = j;
  m.a1 = j;
  m.a2 = j;
  m.a3 = j;
  n.next = m;
  sink(2, n.read(n, 2));
}

class s_Node2 {
  String a0 = '';
  String a1 = '';
  String a2 = '';
  String a3 = '';
  s_Node2? next;
  void Function()? later;

  String read(s_Node2 other, int left) {
    final a0 = this.a0;
    final a1 = this.a1;
    final a2 = this.a2;
    final a3 = this.a3;
    final nx = this.next;
    other.later = () {
      other.a0 = a0;
      other.a1 = a1;
      other.a2 = a2;
      other.a3 = a3;
      this.next = nx;
    };
    if (left > 0) {
      other.read(s_Node2(), left - 1);
    }
    return a0;
  }
}

void s_u2() {
  final k = sourceString(4);
  final n = s_Node2();
  n.a0 = k;
  n.a1 = k;
  n.a2 = k;
  n.a3 = k;
  final j = sourceString(5);
  final m = s_Node2();
  m.a0 = j;
  m.a1 = j;
  m.a2 = j;
  m.a3 = j;
  n.next = m;
  sinkString(2, n.read(n, 2));
}

class Node3 {
  int a0 = 0;
  int a1 = 0;
  int a2 = 0;
  int a3 = 0;
  Node3? next;
  void Function()? later;

  int read(Node3 other, int left) {
    final a0 = this.a0;
    final a1 = this.a1;
    final a2 = this.a2;
    final a3 = this.a3;
    final nx = this.next;
    other.later = () {
      other.a0 = a0;
      other.a1 = a1;
      other.a2 = a2;
      other.a3 = a3;
      this.next = nx;
    };
    if (left > 0) {
      other.read(Node3(), left - 1);
    }
    return a0;
  }
}

void u3() {
  final k = source(6);
  final n = Node3();
  n.a0 = k;
  n.a1 = k;
  n.a2 = k;
  n.a3 = k;
  final j = source(7);
  final m = Node3();
  m.a0 = j;
  m.a1 = j;
  m.a2 = j;
  m.a3 = j;
  n.next = m;
  sink(3, n.read(n, 2));
}

class s_Node3 {
  String a0 = '';
  String a1 = '';
  String a2 = '';
  String a3 = '';
  s_Node3? next;
  void Function()? later;

  String read(s_Node3 other, int left) {
    final a0 = this.a0;
    final a1 = this.a1;
    final a2 = this.a2;
    final a3 = this.a3;
    final nx = this.next;
    other.later = () {
      other.a0 = a0;
      other.a1 = a1;
      other.a2 = a2;
      other.a3 = a3;
      this.next = nx;
    };
    if (left > 0) {
      other.read(s_Node3(), left - 1);
    }
    return a0;
  }
}

void s_u3() {
  final k = sourceString(6);
  final n = s_Node3();
  n.a0 = k;
  n.a1 = k;
  n.a2 = k;
  n.a3 = k;
  final j = sourceString(7);
  final m = s_Node3();
  m.a0 = j;
  m.a1 = j;
  m.a2 = j;
  m.a3 = j;
  n.next = m;
  sinkString(3, n.read(n, 2));
}

class Node4 {
  int a0 = 0;
  int a1 = 0;
  int a2 = 0;
  int a3 = 0;
  Node4? next;
  void Function()? later;

  int read(Node4 other, int left) {
    final a0 = this.a0;
    final a1 = this.a1;
    final a2 = this.a2;
    final a3 = this.a3;
    final nx = this.next;
    other.later = () {
      other.a0 = a0;
      other.a1 = a1;
      other.a2 = a2;
      other.a3 = a3;
      this.next = nx;
    };
    if (left > 0) {
      other.read(Node4(), left - 1);
    }
    return a0;
  }
}

void u4() {
  final k = source(8);
  final n = Node4();
  n.a0 = k;
  n.a1 = k;
  n.a2 = k;
  n.a3 = k;
  final j = source(9);
  final m = Node4();
  m.a0 = j;
  m.a1 = j;
  m.a2 = j;
  m.a3 = j;
  n.next = m;
  sink(4, n.read(n, 2));
}

class s_Node4 {
  String a0 = '';
  String a1 = '';
  String a2 = '';
  String a3 = '';
  s_Node4? next;
  void Function()? later;

  String read(s_Node4 other, int left) {
    final a0 = this.a0;
    final a1 = this.a1;
    final a2 = this.a2;
    final a3 = this.a3;
    final nx = this.next;
    other.later = () {
      other.a0 = a0;
      other.a1 = a1;
      other.a2 = a2;
      other.a3 = a3;
      this.next = nx;
    };
    if (left > 0) {
      other.read(s_Node4(), left - 1);
    }
    return a0;
  }
}

void s_u4() {
  final k = sourceString(8);
  final n = s_Node4();
  n.a0 = k;
  n.a1 = k;
  n.a2 = k;
  n.a3 = k;
  final j = sourceString(9);
  final m = s_Node4();
  m.a0 = j;
  m.a1 = j;
  m.a2 = j;
  m.a3 = j;
  n.next = m;
  sinkString(4, n.read(n, 2));
}

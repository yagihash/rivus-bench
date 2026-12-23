import 'bench.dart';

class Node10 {
  int a0 = 0;
  int a1 = 0;
  int a2 = 0;
  int a3 = 0;
  Node10? next;
  void Function()? later;

  int read(Node10 other, int left) {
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
      other.read(Node10(), left - 1);
    }
    return a0;
  }
}

void u10() {
  final k = source(20);
  final n = Node10();
  n.a0 = k;
  n.a1 = k;
  n.a2 = k;
  n.a3 = k;
  final j = source(21);
  final m = Node10();
  m.a0 = j;
  m.a1 = j;
  m.a2 = j;
  m.a3 = j;
  n.next = m;
  sink(10, n.read(n, 2));
}

class s_Node10 {
  String a0 = '';
  String a1 = '';
  String a2 = '';
  String a3 = '';
  s_Node10? next;
  void Function()? later;

  String read(s_Node10 other, int left) {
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
      other.read(s_Node10(), left - 1);
    }
    return a0;
  }
}

void s_u10() {
  final k = sourceString(20);
  final n = s_Node10();
  n.a0 = k;
  n.a1 = k;
  n.a2 = k;
  n.a3 = k;
  final j = sourceString(21);
  final m = s_Node10();
  m.a0 = j;
  m.a1 = j;
  m.a2 = j;
  m.a3 = j;
  n.next = m;
  sinkString(10, n.read(n, 2));
}

class Node11 {
  int a0 = 0;
  int a1 = 0;
  int a2 = 0;
  int a3 = 0;
  Node11? next;
  void Function()? later;

  int read(Node11 other, int left) {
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
      other.read(Node11(), left - 1);
    }
    return a0;
  }
}

void u11() {
  final k = source(22);
  final n = Node11();
  n.a0 = k;
  n.a1 = k;
  n.a2 = k;
  n.a3 = k;
  final j = source(23);
  final m = Node11();
  m.a0 = j;
  m.a1 = j;
  m.a2 = j;
  m.a3 = j;
  n.next = m;
  sink(11, n.read(n, 2));
}

class s_Node11 {
  String a0 = '';
  String a1 = '';
  String a2 = '';
  String a3 = '';
  s_Node11? next;
  void Function()? later;

  String read(s_Node11 other, int left) {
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
      other.read(s_Node11(), left - 1);
    }
    return a0;
  }
}

void s_u11() {
  final k = sourceString(22);
  final n = s_Node11();
  n.a0 = k;
  n.a1 = k;
  n.a2 = k;
  n.a3 = k;
  final j = sourceString(23);
  final m = s_Node11();
  m.a0 = j;
  m.a1 = j;
  m.a2 = j;
  m.a3 = j;
  n.next = m;
  sinkString(11, n.read(n, 2));
}

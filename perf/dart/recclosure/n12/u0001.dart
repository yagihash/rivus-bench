import 'bench.dart';

class Node5 {
  int a0 = 0;
  int a1 = 0;
  int a2 = 0;
  int a3 = 0;
  Node5? next;
  void Function()? later;

  int read(Node5 other, int left) {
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
      other.read(Node5(), left - 1);
    }
    return a0;
  }
}

void u5() {
  final k = source(10);
  final n = Node5();
  n.a0 = k;
  n.a1 = k;
  n.a2 = k;
  n.a3 = k;
  final j = source(11);
  final m = Node5();
  m.a0 = j;
  m.a1 = j;
  m.a2 = j;
  m.a3 = j;
  n.next = m;
  sink(5, n.read(n, 2));
}

class s_Node5 {
  String a0 = '';
  String a1 = '';
  String a2 = '';
  String a3 = '';
  s_Node5? next;
  void Function()? later;

  String read(s_Node5 other, int left) {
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
      other.read(s_Node5(), left - 1);
    }
    return a0;
  }
}

void s_u5() {
  final k = sourceString(10);
  final n = s_Node5();
  n.a0 = k;
  n.a1 = k;
  n.a2 = k;
  n.a3 = k;
  final j = sourceString(11);
  final m = s_Node5();
  m.a0 = j;
  m.a1 = j;
  m.a2 = j;
  m.a3 = j;
  n.next = m;
  sinkString(5, n.read(n, 2));
}

class Node6 {
  int a0 = 0;
  int a1 = 0;
  int a2 = 0;
  int a3 = 0;
  Node6? next;
  void Function()? later;

  int read(Node6 other, int left) {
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
      other.read(Node6(), left - 1);
    }
    return a0;
  }
}

void u6() {
  final k = source(12);
  final n = Node6();
  n.a0 = k;
  n.a1 = k;
  n.a2 = k;
  n.a3 = k;
  final j = source(13);
  final m = Node6();
  m.a0 = j;
  m.a1 = j;
  m.a2 = j;
  m.a3 = j;
  n.next = m;
  sink(6, n.read(n, 2));
}

class s_Node6 {
  String a0 = '';
  String a1 = '';
  String a2 = '';
  String a3 = '';
  s_Node6? next;
  void Function()? later;

  String read(s_Node6 other, int left) {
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
      other.read(s_Node6(), left - 1);
    }
    return a0;
  }
}

void s_u6() {
  final k = sourceString(12);
  final n = s_Node6();
  n.a0 = k;
  n.a1 = k;
  n.a2 = k;
  n.a3 = k;
  final j = sourceString(13);
  final m = s_Node6();
  m.a0 = j;
  m.a1 = j;
  m.a2 = j;
  m.a3 = j;
  n.next = m;
  sinkString(6, n.read(n, 2));
}

class Node7 {
  int a0 = 0;
  int a1 = 0;
  int a2 = 0;
  int a3 = 0;
  Node7? next;
  void Function()? later;

  int read(Node7 other, int left) {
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
      other.read(Node7(), left - 1);
    }
    return a0;
  }
}

void u7() {
  final k = source(14);
  final n = Node7();
  n.a0 = k;
  n.a1 = k;
  n.a2 = k;
  n.a3 = k;
  final j = source(15);
  final m = Node7();
  m.a0 = j;
  m.a1 = j;
  m.a2 = j;
  m.a3 = j;
  n.next = m;
  sink(7, n.read(n, 2));
}

class s_Node7 {
  String a0 = '';
  String a1 = '';
  String a2 = '';
  String a3 = '';
  s_Node7? next;
  void Function()? later;

  String read(s_Node7 other, int left) {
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
      other.read(s_Node7(), left - 1);
    }
    return a0;
  }
}

void s_u7() {
  final k = sourceString(14);
  final n = s_Node7();
  n.a0 = k;
  n.a1 = k;
  n.a2 = k;
  n.a3 = k;
  final j = sourceString(15);
  final m = s_Node7();
  m.a0 = j;
  m.a1 = j;
  m.a2 = j;
  m.a3 = j;
  n.next = m;
  sinkString(7, n.read(n, 2));
}

class Node8 {
  int a0 = 0;
  int a1 = 0;
  int a2 = 0;
  int a3 = 0;
  Node8? next;
  void Function()? later;

  int read(Node8 other, int left) {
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
      other.read(Node8(), left - 1);
    }
    return a0;
  }
}

void u8() {
  final k = source(16);
  final n = Node8();
  n.a0 = k;
  n.a1 = k;
  n.a2 = k;
  n.a3 = k;
  final j = source(17);
  final m = Node8();
  m.a0 = j;
  m.a1 = j;
  m.a2 = j;
  m.a3 = j;
  n.next = m;
  sink(8, n.read(n, 2));
}

class s_Node8 {
  String a0 = '';
  String a1 = '';
  String a2 = '';
  String a3 = '';
  s_Node8? next;
  void Function()? later;

  String read(s_Node8 other, int left) {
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
      other.read(s_Node8(), left - 1);
    }
    return a0;
  }
}

void s_u8() {
  final k = sourceString(16);
  final n = s_Node8();
  n.a0 = k;
  n.a1 = k;
  n.a2 = k;
  n.a3 = k;
  final j = sourceString(17);
  final m = s_Node8();
  m.a0 = j;
  m.a1 = j;
  m.a2 = j;
  m.a3 = j;
  n.next = m;
  sinkString(8, n.read(n, 2));
}

class Node9 {
  int a0 = 0;
  int a1 = 0;
  int a2 = 0;
  int a3 = 0;
  Node9? next;
  void Function()? later;

  int read(Node9 other, int left) {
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
      other.read(Node9(), left - 1);
    }
    return a0;
  }
}

void u9() {
  final k = source(18);
  final n = Node9();
  n.a0 = k;
  n.a1 = k;
  n.a2 = k;
  n.a3 = k;
  final j = source(19);
  final m = Node9();
  m.a0 = j;
  m.a1 = j;
  m.a2 = j;
  m.a3 = j;
  n.next = m;
  sink(9, n.read(n, 2));
}

class s_Node9 {
  String a0 = '';
  String a1 = '';
  String a2 = '';
  String a3 = '';
  s_Node9? next;
  void Function()? later;

  String read(s_Node9 other, int left) {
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
      other.read(s_Node9(), left - 1);
    }
    return a0;
  }
}

void s_u9() {
  final k = sourceString(18);
  final n = s_Node9();
  n.a0 = k;
  n.a1 = k;
  n.a2 = k;
  n.a3 = k;
  final j = sourceString(19);
  final m = s_Node9();
  m.a0 = j;
  m.a1 = j;
  m.a2 = j;
  m.a3 = j;
  n.next = m;
  sinkString(9, n.read(n, 2));
}

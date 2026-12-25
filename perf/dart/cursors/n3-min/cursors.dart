class Node1 {
  Node1(this.val, [this.next]);
  final int val;
  final Node1? next;
}

class C0 implements Iterator<int> {
  C0(this.data);
  final List<int> data;
  int pos = -1;

  @override
  bool moveNext() {
    pos++;
    return pos < data.length;
  }

  @override
  int get current {
    return data[pos];
  }
}

class C1 implements Iterator<int> {
  C1(this.head);
  final Node1 head;
  late Node1 cur;
  late Node1? rest = head;

  @override
  bool moveNext() {
    final r = rest;
    if (r == null) {
      return false;
    }
    cur = r;
    rest = r.next;
    return true;
  }

  @override
  int get current {
    return cur.val;
  }
}

class C2 implements Iterator<int> {
  C2(this.first, this.second);
  final int first;
  final int second;
  int state = 0;

  @override
  bool moveNext() {
    state++;
    return state <= 2;
  }

  @override
  int get current {
    if (state == 1) {
      return first;
    }
    return second;
  }
}

class s_Node1 {
  s_Node1(this.val, [this.next]);
  final String val;
  final s_Node1? next;
}

class s_C0 implements Iterator<String> {
  s_C0(this.data);
  final List<String> data;
  int pos = -1;

  @override
  bool moveNext() {
    pos++;
    return pos < data.length;
  }

  @override
  String get current {
    return data[pos];
  }
}

class s_C1 implements Iterator<String> {
  s_C1(this.head);
  final s_Node1 head;
  late s_Node1 cur;
  late s_Node1? rest = head;

  @override
  bool moveNext() {
    final r = rest;
    if (r == null) {
      return false;
    }
    cur = r;
    rest = r.next;
    return true;
  }

  @override
  String get current {
    return cur.val;
  }
}

class s_C2 implements Iterator<String> {
  s_C2(this.first, this.second);
  final String first;
  final String second;
  int state = 0;

  @override
  bool moveNext() {
    state++;
    return state <= 2;
  }

  @override
  String get current {
    if (state == 1) {
      return first;
    }
    return second;
  }
}

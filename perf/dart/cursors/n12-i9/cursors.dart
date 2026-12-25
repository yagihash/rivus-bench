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

class C3 implements Iterator<int> {
  C3(this.ring, this.head);
  final List<int> ring;
  final int head;
  int step = 0;

  @override
  bool moveNext() {
    step++;
    return step <= ring.length;
  }

  @override
  int get current {
    return ring[(head + step - 1) % ring.length];
  }
}

class C4 implements Iterator<int> {
  C4(this.rev);
  final List<int> rev;
  late int pos = rev.length;

  @override
  bool moveNext() {
    if (pos == 0) {
      return false;
    }
    pos--;
    return true;
  }

  @override
  int get current {
    return rev[pos];
  }
}

class C5 implements Iterator<int> {
  C5(this.back);
  final List<int> back;
  final List<int> front = [];
  int cur = 0;

  @override
  bool moveNext() {
    if (front.isEmpty) {
      while (back.isNotEmpty) {
        front.add(back.removeLast());
      }
    }
    if (front.isEmpty) {
      return false;
    }
    cur = front.removeLast();
    return true;
  }

  @override
  int get current {
    return cur;
  }
}

class C6 implements Iterator<int> {
  C6(this.even, this.odd);
  final List<int> even;
  final List<int> odd;
  int pos = -1;

  @override
  bool moveNext() {
    pos++;
    return pos < even.length + odd.length;
  }

  @override
  int get current {
    if (pos % 2 == 0) {
      return even[pos ~/ 2];
    }
    return odd[pos ~/ 2];
  }
}

class C7 implements Iterator<int> {
  C7(this.data, this.order);
  final List<int> data;
  final List<int> order;
  int pos = -1;

  @override
  bool moveNext() {
    pos++;
    return pos < order.length;
  }

  @override
  int get current {
    return data[order[pos]];
  }
}

class C8 implements Iterator<int> {
  C8(this.chunks);
  final List<List<int>> chunks;
  int chunk = 0;
  int off = -1;

  @override
  bool moveNext() {
    off++;
    while (chunk < chunks.length && off >= chunks[chunk].length) {
      chunk++;
      off = 0;
    }
    return chunk < chunks.length;
  }

  @override
  int get current {
    return chunks[chunk][off];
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

class s_C3 implements Iterator<String> {
  s_C3(this.ring, this.head);
  final List<String> ring;
  final int head;
  int step = 0;

  @override
  bool moveNext() {
    step++;
    return step <= ring.length;
  }

  @override
  String get current {
    return ring[(head + step - 1) % ring.length];
  }
}

class s_C4 implements Iterator<String> {
  s_C4(this.rev);
  final List<String> rev;
  late int pos = rev.length;

  @override
  bool moveNext() {
    if (pos == 0) {
      return false;
    }
    pos--;
    return true;
  }

  @override
  String get current {
    return rev[pos];
  }
}

class s_C5 implements Iterator<String> {
  s_C5(this.back);
  final List<String> back;
  final List<String> front = [];
  String cur = '';

  @override
  bool moveNext() {
    if (front.isEmpty) {
      while (back.isNotEmpty) {
        front.add(back.removeLast());
      }
    }
    if (front.isEmpty) {
      return false;
    }
    cur = front.removeLast();
    return true;
  }

  @override
  String get current {
    return cur;
  }
}

class s_C6 implements Iterator<String> {
  s_C6(this.even, this.odd);
  final List<String> even;
  final List<String> odd;
  int pos = -1;

  @override
  bool moveNext() {
    pos++;
    return pos < even.length + odd.length;
  }

  @override
  String get current {
    if (pos % 2 == 0) {
      return even[pos ~/ 2];
    }
    return odd[pos ~/ 2];
  }
}

class s_C7 implements Iterator<String> {
  s_C7(this.data, this.order);
  final List<String> data;
  final List<int> order;
  int pos = -1;

  @override
  bool moveNext() {
    pos++;
    return pos < order.length;
  }

  @override
  String get current {
    return data[order[pos]];
  }
}

class s_C8 implements Iterator<String> {
  s_C8(this.chunks);
  final List<List<String>> chunks;
  int chunk = 0;
  int off = -1;

  @override
  bool moveNext() {
    off++;
    while (chunk < chunks.length && off >= chunks[chunk].length) {
      chunk++;
      off = 0;
    }
    return chunk < chunks.length;
  }

  @override
  String get current {
    return chunks[chunk][off];
  }
}

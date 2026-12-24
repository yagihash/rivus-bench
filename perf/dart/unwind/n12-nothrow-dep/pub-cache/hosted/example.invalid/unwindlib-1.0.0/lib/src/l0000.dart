import '../unwindlib.dart';

class Node {
  int name;
  int attr = 0;
  final List<Node> kids = [];
  Node(this.name);
}

class Builder {
  final Node root;
  late Node _cur = root;
  Builder(int name) : root = Node(name);

  Node element(int name, void Function()? nest) {
    final n = Node(name);
    final p = _cur;
    p.kids.add(n);
    if (nest != null) {
      _cur = n;
      nest();
      _cur = p;
    }
    return n;
  }

  Node get cur => _cur;
}

class Failure implements Exception {
  final Builder builder;
  final Node node;
  Failure(this.builder, this.node);
}

class SNode {
  String name;
  String attr = '';
  final List<SNode> kids = [];
  SNode(this.name);
}

class SBuilder {
  final SNode root;
  late SNode _cur = root;
  SBuilder(String name) : root = SNode(name);

  SNode element(String name, void Function()? nest) {
    final n = SNode(name);
    final p = _cur;
    p.kids.add(n);
    if (nest != null) {
      _cur = n;
      nest();
      _cur = p;
    }
    return n;
  }

  SNode get cur => _cur;
}

class SFailure implements Exception {
  final SBuilder builder;
  final SNode node;
  SFailure(this.builder, this.node);
}

void level0(Builder b, int v, int a) {
  b.element(0, null);
  b.element(1, null);
  b.element(2, () => level1(b, v, a));
}

void s_level0(SBuilder b, String v, String a) {
  b.element('e0', null);
  b.element('e1', null);
  b.element('e2', () => s_level1(b, v, a));
}

void level1(Builder b, int v, int a) {
  b.element(3, null);
  b.element(4, null);
  b.element(5, () => level2(b, v, a));
}

void s_level1(SBuilder b, String v, String a) {
  b.element('e3', null);
  b.element('e4', null);
  b.element('e5', () => s_level2(b, v, a));
}

void level2(Builder b, int v, int a) {
  b.element(6, null);
  b.element(7, null);
  b.element(8, () => level3(b, v, a));
}

void s_level2(SBuilder b, String v, String a) {
  b.element('e6', null);
  b.element('e7', null);
  b.element('e8', () => s_level3(b, v, a));
}

void level3(Builder b, int v, int a) {
  b.element(9, null);
  b.element(10, null);
  b.element(11, () => level4(b, v, a));
}

void s_level3(SBuilder b, String v, String a) {
  b.element('e9', null);
  b.element('e10', null);
  b.element('e11', () => s_level4(b, v, a));
}

void level4(Builder b, int v, int a) {
  b.element(12, null);
  b.element(13, null);
  b.element(14, () => level5(b, v, a));
}

void s_level4(SBuilder b, String v, String a) {
  b.element('e12', null);
  b.element('e13', null);
  b.element('e14', () => s_level5(b, v, a));
}

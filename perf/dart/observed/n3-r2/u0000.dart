import 'bench.dart';
import 'observed.dart';

class Formula0 extends Item implements Follower {
  Formula0(this._left, this._right) : super(0);

  final Item _left;
  final Item _right;
  bool _ready = false;

  @override
  int get value {
    if (!_ready) {
      _ready = true;
      value = _left.value + _right.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value + _right.value;
  }
}

void column0() {
  final base = Item(0);
  final other = Item(1);
  final step0 = Formula0(base, other);
  base.follow(step0);
  other.follow(step0);
  step0.follow(Watch(step0, (v) => sink(0, v)));
  base.value = source(0);
}

class s_Formula0 extends s_Item implements s_Follower {
  s_Formula0(this._left, this._right) : super('');

  final s_Item _left;
  final s_Item _right;
  bool _ready = false;

  @override
  String get value {
    if (!_ready) {
      _ready = true;
      value = _left.value + _right.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value + _right.value;
  }
}

void s_column0() {
  final base = s_Item('');
  final other = s_Item('a');
  final step0 = s_Formula0(base, other);
  base.follow(step0);
  other.follow(step0);
  step0.follow(s_Watch(step0, (v) => sinkString(0, v)));
  base.value = sourceString(0);
}

class Formula1 extends Item implements Follower {
  Formula1(this._left, this._right) : super(0);

  final Item _left;
  final Item _right;
  bool _ready = false;

  @override
  int get value {
    if (!_ready) {
      _ready = true;
      value = _left.value + _right.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value + _right.value;
  }
}

void column1() {
  final base = Item(0);
  final other = Item(1);
  final step0 = Formula1(base, other);
  base.follow(step0);
  other.follow(step0);
  step0.follow(Watch(step0, (v) => sink(1, v)));
  base.value = source(1);
}

class s_Formula1 extends s_Item implements s_Follower {
  s_Formula1(this._left, this._right) : super('');

  final s_Item _left;
  final s_Item _right;
  bool _ready = false;

  @override
  String get value {
    if (!_ready) {
      _ready = true;
      value = _left.value + _right.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value + _right.value;
  }
}

void s_column1() {
  final base = s_Item('');
  final other = s_Item('a');
  final step0 = s_Formula1(base, other);
  base.follow(step0);
  other.follow(step0);
  step0.follow(s_Watch(step0, (v) => sinkString(1, v)));
  base.value = sourceString(1);
}

class Formula2 extends Item implements Follower {
  Formula2(this._left, this._right) : super(0);

  final Item _left;
  final Item _right;
  bool _ready = false;

  @override
  int get value {
    if (!_ready) {
      _ready = true;
      value = _left.value + _right.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value + _right.value;
  }
}

void column2() {
  final base = Item(0);
  final other = Item(1);
  final step0 = Formula2(base, other);
  base.follow(step0);
  other.follow(step0);
  step0.follow(Watch(step0, (v) => sink(2, v)));
  base.value = source(2);
}

class s_Formula2 extends s_Item implements s_Follower {
  s_Formula2(this._left, this._right) : super('');

  final s_Item _left;
  final s_Item _right;
  bool _ready = false;

  @override
  String get value {
    if (!_ready) {
      _ready = true;
      value = _left.value + _right.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value + _right.value;
  }
}

void s_column2() {
  final base = s_Item('');
  final other = s_Item('a');
  final step0 = s_Formula2(base, other);
  base.follow(step0);
  other.follow(step0);
  step0.follow(s_Watch(step0, (v) => sinkString(2, v)));
  base.value = sourceString(2);
}

import 'bench.dart';
import 'observed.dart';

class Formula5 extends Item implements Follower {
  Formula5(this._left) : super(0);

  final Item _left;
  bool _ready = false;

  @override
  int get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

void column5() {
  final base = Item(0);
  final step0 = Formula5(base);
  base.follow(step0);
  step0.follow(Watch(step0, (v) => sink(5, v)));
  base.value = source(5);
}

class s_Formula5 extends s_Item implements s_Follower {
  s_Formula5(this._left) : super('');

  final s_Item _left;
  bool _ready = false;

  @override
  String get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

void s_column5() {
  final base = s_Item('');
  final step0 = s_Formula5(base);
  base.follow(step0);
  step0.follow(s_Watch(step0, (v) => sinkString(5, v)));
  base.value = sourceString(5);
}

class Formula6 extends Item implements Follower {
  Formula6(this._left) : super(0);

  final Item _left;
  bool _ready = false;

  @override
  int get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

void column6() {
  final base = Item(0);
  final step0 = Formula6(base);
  base.follow(step0);
  step0.follow(Watch(step0, (v) => sink(6, v)));
  base.value = source(6);
}

class s_Formula6 extends s_Item implements s_Follower {
  s_Formula6(this._left) : super('');

  final s_Item _left;
  bool _ready = false;

  @override
  String get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

void s_column6() {
  final base = s_Item('');
  final step0 = s_Formula6(base);
  base.follow(step0);
  step0.follow(s_Watch(step0, (v) => sinkString(6, v)));
  base.value = sourceString(6);
}

class Formula7 extends Item implements Follower {
  Formula7(this._left) : super(0);

  final Item _left;
  bool _ready = false;

  @override
  int get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

void column7() {
  final base = Item(0);
  final step0 = Formula7(base);
  base.follow(step0);
  step0.follow(Watch(step0, (v) => sink(7, v)));
  base.value = source(7);
}

class s_Formula7 extends s_Item implements s_Follower {
  s_Formula7(this._left) : super('');

  final s_Item _left;
  bool _ready = false;

  @override
  String get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

void s_column7() {
  final base = s_Item('');
  final step0 = s_Formula7(base);
  base.follow(step0);
  step0.follow(s_Watch(step0, (v) => sinkString(7, v)));
  base.value = sourceString(7);
}

class Formula8 extends Item implements Follower {
  Formula8(this._left) : super(0);

  final Item _left;
  bool _ready = false;

  @override
  int get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

void column8() {
  final base = Item(0);
  final step0 = Formula8(base);
  base.follow(step0);
  step0.follow(Watch(step0, (v) => sink(8, v)));
  base.value = source(8);
}

class s_Formula8 extends s_Item implements s_Follower {
  s_Formula8(this._left) : super('');

  final s_Item _left;
  bool _ready = false;

  @override
  String get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

void s_column8() {
  final base = s_Item('');
  final step0 = s_Formula8(base);
  base.follow(step0);
  step0.follow(s_Watch(step0, (v) => sinkString(8, v)));
  base.value = sourceString(8);
}

class Formula9 extends Item implements Follower {
  Formula9(this._left) : super(0);

  final Item _left;
  bool _ready = false;

  @override
  int get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

void column9() {
  final base = Item(0);
  final step0 = Formula9(base);
  base.follow(step0);
  step0.follow(Watch(step0, (v) => sink(9, v)));
  base.value = source(9);
}

class s_Formula9 extends s_Item implements s_Follower {
  s_Formula9(this._left) : super('');

  final s_Item _left;
  bool _ready = false;

  @override
  String get value {
    if (!_ready) {
      _ready = true;
      value = _left.value;
    }
    return super.value;
  }

  @override
  void refresh() {
    value = _left.value;
  }
}

void s_column9() {
  final base = s_Item('');
  final step0 = s_Formula9(base);
  base.follow(step0);
  step0.follow(s_Watch(step0, (v) => sinkString(9, v)));
  base.value = sourceString(9);
}

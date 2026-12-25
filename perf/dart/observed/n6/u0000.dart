import 'bench.dart';
import 'observed.dart';

class Formula0 extends Item implements Follower {
  Formula0(this._left) : super(0);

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

void column0() {
  final base = Item(0);
  final step0 = Formula0(base);
  base.follow(step0);
  step0.follow(Watch(step0, (v) => sink(0, v)));
  base.value = source(0);
}

class s_Formula0 extends s_Item implements s_Follower {
  s_Formula0(this._left) : super('');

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

void s_column0() {
  final base = s_Item('');
  final step0 = s_Formula0(base);
  base.follow(step0);
  step0.follow(s_Watch(step0, (v) => sinkString(0, v)));
  base.value = sourceString(0);
}

class Formula1 extends Item implements Follower {
  Formula1(this._left) : super(0);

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

void column1() {
  final base = Item(0);
  final step0 = Formula1(base);
  base.follow(step0);
  step0.follow(Watch(step0, (v) => sink(1, v)));
  base.value = source(1);
}

class s_Formula1 extends s_Item implements s_Follower {
  s_Formula1(this._left) : super('');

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

void s_column1() {
  final base = s_Item('');
  final step0 = s_Formula1(base);
  base.follow(step0);
  step0.follow(s_Watch(step0, (v) => sinkString(1, v)));
  base.value = sourceString(1);
}

class Formula2 extends Item implements Follower {
  Formula2(this._left) : super(0);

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

void column2() {
  final base = Item(0);
  final step0 = Formula2(base);
  base.follow(step0);
  step0.follow(Watch(step0, (v) => sink(2, v)));
  base.value = source(2);
}

class s_Formula2 extends s_Item implements s_Follower {
  s_Formula2(this._left) : super('');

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

void s_column2() {
  final base = s_Item('');
  final step0 = s_Formula2(base);
  base.follow(step0);
  step0.follow(s_Watch(step0, (v) => sinkString(2, v)));
  base.value = sourceString(2);
}

class Formula3 extends Item implements Follower {
  Formula3(this._left) : super(0);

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

void column3() {
  final base = Item(0);
  final step0 = Formula3(base);
  base.follow(step0);
  step0.follow(Watch(step0, (v) => sink(3, v)));
  base.value = source(3);
}

class s_Formula3 extends s_Item implements s_Follower {
  s_Formula3(this._left) : super('');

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

void s_column3() {
  final base = s_Item('');
  final step0 = s_Formula3(base);
  base.follow(step0);
  step0.follow(s_Watch(step0, (v) => sinkString(3, v)));
  base.value = sourceString(3);
}

class Formula4 extends Item implements Follower {
  Formula4(this._left) : super(0);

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

void column4() {
  final base = Item(0);
  final step0 = Formula4(base);
  base.follow(step0);
  step0.follow(Watch(step0, (v) => sink(4, v)));
  base.value = source(4);
}

class s_Formula4 extends s_Item implements s_Follower {
  s_Formula4(this._left) : super('');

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

void s_column4() {
  final base = s_Item('');
  final step0 = s_Formula4(base);
  base.follow(step0);
  step0.follow(s_Watch(step0, (v) => sinkString(4, v)));
  base.value = sourceString(4);
}

import 'bench.dart';
import 'observed.dart';

class Formula10 extends Item implements Follower {
  Formula10(this._left) : super(0);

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

void column10() {
  final base = Item(0);
  final step0 = Formula10(base);
  base.follow(step0);
  step0.follow(Watch(step0, (v) => sink(10, v)));
  base.value = source(10);
}

class s_Formula10 extends s_Item implements s_Follower {
  s_Formula10(this._left) : super('');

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

void s_column10() {
  final base = s_Item('');
  final step0 = s_Formula10(base);
  base.follow(step0);
  step0.follow(s_Watch(step0, (v) => sinkString(10, v)));
  base.value = sourceString(10);
}

class Formula11 extends Item implements Follower {
  Formula11(this._left) : super(0);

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

void column11() {
  final base = Item(0);
  final step0 = Formula11(base);
  base.follow(step0);
  step0.follow(Watch(step0, (v) => sink(11, v)));
  base.value = source(11);
}

class s_Formula11 extends s_Item implements s_Follower {
  s_Formula11(this._left) : super('');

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

void s_column11() {
  final base = s_Item('');
  final step0 = s_Formula11(base);
  base.follow(step0);
  step0.follow(s_Watch(step0, (v) => sinkString(11, v)));
  base.value = sourceString(11);
}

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

abstract interface class Follower {
  void refresh();
}

class Item {
  Item(this._held);

  int _held;
  final List<Follower> _followers = [];

  void follow(Follower next) => _followers.add(next);

  int get value => _held;

  set value(int next) {
    if (next == value) return;
    _held = next;
    for (final follower in _followers) {
      follower.refresh();
    }
  }
}

class Watch implements Follower {
  Watch(this._from, this._show) : _last = Item(_from.value);

  final Item _from;
  final void Function(int) _show;
  final Item _last;

  @override
  void refresh() {
    final now = _from.value;
    if (now == _last.value) return;
    _last.value = now;
    _show(now);
  }
}

abstract interface class s_Follower {
  void refresh();
}

class s_Item {
  s_Item(this._held);

  String _held;
  final List<s_Follower> _followers = [];

  void follow(s_Follower next) => _followers.add(next);

  String get value => _held;

  set value(String next) {
    if (next == value) return;
    _held = next;
    for (final follower in _followers) {
      follower.refresh();
    }
  }
}

class s_Watch implements s_Follower {
  s_Watch(this._from, this._show) : _last = s_Item(_from.value);

  final s_Item _from;
  final void Function(String) _show;
  final s_Item _last;

  @override
  void refresh() {
    final now = _from.value;
    if (now == _last.value) return;
    _last.value = now;
    _show(now);
  }
}
